package agentmanager

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"
	"github.com/jzero-io/jzero/core/stores/condition"
	"github.com/zeromicro/go-zero/core/logx"

	messagesmodel "github.com/jzero-io/jzero-admin/server/internal/model/ai_agent_messages"
	sessionsmodel "github.com/jzero-io/jzero-admin/server/internal/model/ai_agent_sessions"
	"github.com/jzero-io/jzero-admin/server/internal/modelmanager"
)

// SSE 事件类型
const (
	EventDelta     = "delta"
	EventReasoning = "reasoning"
	EventDone      = "done"
	EventError     = "error"
)

// ChatEvent SSE 事件 (每行 data: <json>)
type ChatEvent struct {
	Type      string `json:"type"`
	Content   string `json:"content,omitempty"`
	Reasoning string `json:"reasoning,omitempty"`
	MessageID uint64 `json:"messageId,omitempty"`
	Message   string `json:"message,omitempty"`
}

// ChatInput 对话输入
type ChatInput struct {
	SessionUUID string
	// Message 用户输入文本 (本轮 user 消息)
	Message string
	// ModelCode 本轮及之后使用的模型 code; 空则沿用会话当前模型
	ModelCode string
	// RoleUUIDs 当前用户角色列表 (模型授权校验用)
	RoleUUIDs []string
}

// chatRun 对话编排内部上下文 (落库所需)
type chatRun struct {
	session *sessionsmodel.AiAgentSessions
	agent   *agentSnapshot
}

// agentSnapshot 编排所需的 Agent 快照
type agentSnapshot struct {
	Uuid         string
	SystemPrompt string
}

// Chat 执行一次流式对话 (logic 层调用):
// 同步校验/加锁/模型确定 → 返回事件通道; 消费事件通道并最终落库 assistant 消息。
// 出错 (非流式阶段) 返回 error 由 logic 层映射 HTTP 状态码; 流式阶段错误走 error 事件。
func (m *AgentManager) Chat(ctx context.Context, userUUID string, in ChatInput) (<-chan ChatEvent, *chatRun, error) {
	// 1. 会话归属与状态校验
	session, err := m.FindSession(ctx, userUUID, in.SessionUUID)
	if err != nil {
		return nil, nil, err
	}
	if session.Status != SessionStatusNormal {
		return nil, nil, ErrSessionReadOnly
	}

	// 2. Agent 归属校验 (会话只读联动已在 DeleteAgent 置 status=2, 此处兜底校验 Agent 存活)
	agent, err := m.FindAgent(ctx, userUUID, session.AgentUuid)
	if err != nil {
		return nil, nil, ErrSessionReadOnly
	}

	// 3. 并发拒绝: 乐观锁 generating 0->1
	if err := m.AcquireGenerating(ctx, session.Id); err != nil {
		return nil, nil, err
	}

	// 4. 模型确定: 入参优先 (下一条消息起生效), 否则会话当前模型
	modelCode := in.ModelCode
	if modelCode == "" {
		modelCode = session.ModelCode
	}
	if modelCode == "" {
		m.ReleaseGenerating(ctx, session.Id)
		return nil, nil, ErrNoModel
	}
	if in.ModelCode != "" && in.ModelCode != session.ModelCode {
		if err := m.UpdateSessionModel(ctx, session.Id, in.ModelCode); err != nil {
			m.ReleaseGenerating(ctx, session.Id)
			return nil, nil, err
		}
	}

	// 5. 模型实例获取 (授权/配额校验在 ModelManager 内完成; 失败需复位开关)
	quotaModel, err := m.modelManager.GetModelForUser(ctx, userUUID, in.RoleUUIDs, modelCode, &modelmanager.ModelOptions{
		AgentCode: agent.Uuid,
		SessionID: session.Uuid,
	})
	if err != nil {
		m.ReleaseGenerating(ctx, session.Id)
		var quotaErr *modelmanager.QuotaExceededError
		if errors.Is(err, modelmanager.ErrNoGrant) || errors.As(err, &quotaErr) {
			return nil, nil, err
		}
		// 实例化失败 (配置非法/厂商不可达) 统一为模型不可用
		return nil, nil, fmt.Errorf("%w: %v", ErrInvalidModel, err)
	}

	run := &chatRun{
		session: session,
		agent:   &agentSnapshot{Uuid: agent.Uuid, SystemPrompt: agent.SystemPrompt},
	}

	events := make(chan ChatEvent, 16)
	go m.streamChat(ctx, events, run, in, modelCode, quotaModel)
	return events, run, nil
}

// streamChat 后台编排: 历史加载 → 用户消息落库 → Runner 消费事件流 → assistant 落库
func (m *AgentManager) streamChat(ctx context.Context, events chan<- ChatEvent, run *chatRun, in ChatInput, modelCode string, quotaModel *modelmanager.QuotaTrackedModel) {
	defer close(events)
	defer m.ReleaseGenerating(context.WithoutCancel(ctx), run.session.Id)

	// 1. 加载历史 (最近 50 条, id ASC) 并解码
	history, err := m.loadHistory(ctx, run.session.Uuid)
	if err != nil {
		events <- ChatEvent{Type: EventError, Message: "加载会话历史失败"}
		return
	}

	// 2. 用户消息落库 + 标题生成 (仅默认标题时自动覆盖)
	userContent := NewUserContent(in.Message)
	if err := m.appendUserMessage(ctx, run.session, userContent); err != nil {
		events <- ChatEvent{Type: EventError, Message: "保存用户消息失败"}
		return
	}

	// 3. 组装模型输入消息 (历史 + 本轮用户消息)
	history = append(history, &MessageRecord{Role: RoleUser, Content: userContent})
	inputMsgs, err := ToAgenticMessages(history)
	if err != nil {
		events <- ChatEvent{Type: EventError, Message: "组装模型输入失败"}
		return
	}

	// 4. eino ADK: ChatModelAgent + Runner (Instruction = agent systemPrompt)
	agent, err := adk.NewTypedChatModelAgent[*schema.AgenticMessage](ctx, &adk.TypedChatModelAgentConfig[*schema.AgenticMessage]{
		Name:        run.agent.Uuid,
		Description: "user-defined agent",
		Instruction: run.agent.SystemPrompt,
		Model:       quotaModel,
	})
	if err != nil {
		events <- ChatEvent{Type: EventError, Message: "创建智能体运行时失败"}
		return
	}
	runner := adk.NewTypedRunner[*schema.AgenticMessage](adk.TypedRunnerConfig[*schema.AgenticMessage]{
		Agent:           agent,
		EnableStreaming: true,
	})

	// 5. 消费事件流: delta 转发; 结束后拼接全量文本落库
	eventsIter := runner.Run(ctx, inputMsgs)
	assistantText, streamErr := collectAssistantText(eventsIter, events)
	if streamErr != nil {
		// 流式中途出错: 用户消息已落库, assistant 不落库, 重试时历史完整
		logx.WithContext(ctx).Errorf("agentmanager: chat stream error, session=%s: %v", run.session.Uuid, streamErr)
		events <- ChatEvent{Type: EventError, Message: "模型回复失败，请重试"}
		return
	}

	// 6. assistant 消息落库 + 会话活跃度刷新
	messageID, err := m.appendAssistantMessage(ctx, run.session.Uuid, assistantText, modelCode)
	if err != nil {
		logx.WithContext(ctx).Errorf("agentmanager: save assistant message failed, session=%s: %v", run.session.Uuid, err)
		events <- ChatEvent{Type: EventError, Message: "保存回复失败"}
		return
	}
	_ = m.TouchSession(ctx, run.session.Id)

	events <- ChatEvent{Type: EventDone, MessageID: messageID}
}

// collectAssistantText 消费 AgentEvent 迭代器: 流式增量转发 delta 事件, 拼接全量 assistant 文本
func collectAssistantText(eventsIter *adk.AsyncIterator[*adk.TypedAgentEvent[*schema.AgenticMessage]], events chan<- ChatEvent) (string, error) {
	var fullText []byte
	for {
		event, ok := eventsIter.Next()
		if !ok {
			break
		}
		if event.Err != nil {
			return "", event.Err
		}
		if event.Output == nil || event.Output.MessageOutput == nil {
			continue
		}
		output := event.Output.MessageOutput
		if output.IsStreaming && output.MessageStream != nil {
			// 流式: 逐帧转发增量文本
			for {
				frame, err := output.MessageStream.Recv()
				if err == io.EOF {
					break
				}
				if err != nil {
					return "", err
				}
				if reasoning := agenticReasoning(frame); reasoning != "" {
					// 思维链增量 (reasoning 块, 不入落库文本)
					events <- ChatEvent{Type: EventReasoning, Reasoning: reasoning}
					continue
				}
				delta := agenticText(frame)
				if delta == "" {
					continue
				}
				fullText = append(fullText, delta...)
				events <- ChatEvent{Type: EventDelta, Content: delta}
			}
			continue
		}
		// 非流式事件: 直接取整段文本
		if text := agenticText(output.Message); text != "" {
			fullText = append(fullText, text...)
		}
	}
	return string(fullText), nil
}

// agenticText 提取 AgenticMessage 中的生成文本 (仅 assistant_gen_text 块)
func agenticText(msg *schema.AgenticMessage) string {
	if msg == nil {
		return ""
	}
	var text []byte
	for _, block := range msg.ContentBlocks {
		if block.AssistantGenText != nil {
			text = append(text, block.AssistantGenText.Text...)
		}
	}
	return string(text)
}

// agenticReasoning 提取 AgenticMessage 中的思维链文本 (reasoning 块, 深度思考模型输出)
func agenticReasoning(msg *schema.AgenticMessage) string {
	if msg == nil {
		return ""
	}
	var text []byte
	for _, block := range msg.ContentBlocks {
		if block.Reasoning != nil {
			text = append(text, block.Reasoning.Text...)
		}
	}
	return string(text)
}

// loadHistory 加载会话最近 N 条历史 (id ASC 返回)
func (m *AgentManager) loadHistory(ctx context.Context, sessionUUID string) ([]*MessageRecord, error) {
	rows, err := m.Model.AiAgentMessages.FindByCondition(ctx, nil,
		condition.NewChain().
			Equal(messagesmodel.SessionUuid, sessionUUID).
			OrderByDesc(messagesmodel.Id).
			Limit(HistoryLimit).
			Build()...)
	if err != nil {
		return nil, err
	}
	// 反转为 ASC (对话时间序)
	records := make([]*MessageRecord, 0, len(rows))
	for i := len(rows) - 1; i >= 0; i-- {
		record, err := ToMessageRecord(rows[i])
		if err != nil {
			// 单条损坏跳过, 不阻塞其余历史 (JSONL 容错性)
			logx.Errorf("agentmanager: skip corrupt message %d: %v", rows[i].Id, err)
			continue
		}
		records = append(records, record)
	}
	return records, nil
}

// appendUserMessage 用户消息落库 + 首条消息自动生成标题
func (m *AgentManager) appendUserMessage(ctx context.Context, session *sessionsmodel.AiAgentSessions, content *MessageContent) error {
	raw, err := EncodeMessageContent(content)
	if err != nil {
		return err
	}
	if err := m.Model.AiAgentMessages.InsertV2(ctx, nil, &messagesmodel.AiAgentMessages{
		SessionUuid: session.Uuid,
		Role:        RoleUser,
		Content:     raw,
	}); err != nil {
		return err
	}
	if session.Title == DefaultSessionTitle {
		title := truncateTitle(content.Text())
		if title != "" {
			return m.Model.AiAgentSessions.UpdateFieldsByCondition(ctx, nil,
				map[string]any{"title": title},
				condition.NewChain().Equal(sessionsmodel.Id, session.Id).Build()...)
		}
	}
	return nil
}

// appendAssistantMessage assistant 消息落库 (model_code 记实际使用模型), 返回消息 ID
func (m *AgentManager) appendAssistantMessage(ctx context.Context, sessionUUID, text, modelCode string) (uint64, error) {
	raw, err := EncodeMessageContent(NewAssistantContent(text))
	if err != nil {
		return 0, err
	}
	msg := &messagesmodel.AiAgentMessages{
		SessionUuid: sessionUUID,
		Role:        RoleAssistant,
		Content:     raw,
		ModelCode:   modelCode,
	}
	if err := m.Model.AiAgentMessages.InsertV2(ctx, nil, msg); err != nil {
		return 0, err
	}
	return msg.Id, nil
}

// truncateTitle 首条用户消息截断 N 字作为标题
func truncateTitle(text string) string {
	runes := []rune(strings.TrimSpace(text))
	if len(runes) == 0 {
		return ""
	}
	if len(runes) > TitleRuneLimit {
		runes = runes[:TitleRuneLimit]
	}
	return string(runes)
}

// GetSessionMessages 加载会话全量消息 (前端进入会话时)
func (m *AgentManager) GetSessionMessages(ctx context.Context, userUUID, sessionUUID string) ([]*MessageRecord, error) {
	if _, err := m.FindSession(ctx, userUUID, sessionUUID); err != nil {
		return nil, err
	}
	rows, err := m.Model.AiAgentMessages.FindByCondition(ctx, nil,
		condition.NewChain().
			Equal(messagesmodel.SessionUuid, sessionUUID).
			OrderByAsc(messagesmodel.Id).
			Build()...)
	if err != nil {
		return nil, err
	}
	records := make([]*MessageRecord, 0, len(rows))
	for _, row := range rows {
		record, err := ToMessageRecord(row)
		if err != nil {
			logx.Errorf("agentmanager: skip corrupt message %d: %v", row.Id, err)
			continue
		}
		records = append(records, record)
	}
	return records, nil
}
