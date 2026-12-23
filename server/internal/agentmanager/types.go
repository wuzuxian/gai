package agentmanager

import (
	"errors"
	"time"

	messagesmodel "github.com/jzero-io/jzero-admin/server/internal/model/ai_agent_messages"
	sessionsmodel "github.com/jzero-io/jzero-admin/server/internal/model/ai_agent_sessions"
	agentsmodel "github.com/jzero-io/jzero-admin/server/internal/model/ai_agents"
)

// 会话状态
const (
	// SessionStatusNormal 正常
	SessionStatusNormal int64 = 1
	// SessionStatusReadOnly 只读 (所属 Agent 已删除, 历史保留可查看, 禁止继续对话)
	SessionStatusReadOnly int64 = 2
	// SessionStatusDisabled 禁用
	SessionStatusDisabled int64 = 0
)

// 默认标题 (首条用户消息截断生成, 仅该值时自动覆盖)
const DefaultSessionTitle = "新会话"

// 上下文策略: 全量历史 + 最近 N 条兜底上限 (不做 token 精算)
const HistoryLimit = 50

// 标题截断长度 (首条用户消息前 N 字)
const TitleRuneLimit = 20

// 运行时错误 (logic 层映射 HTTP 状态码)
var (
	// ErrAgentNotFound Agent 不存在 (含他人 Agent)
	ErrAgentNotFound = errors.New("agent not found")
	// ErrSessionNotFound 会话不存在 (含他人会话/已软删)
	ErrSessionNotFound = errors.New("session not found")
	// ErrSessionReadOnly 只读会话 (所属 Agent 已删除), 禁止继续对话
	ErrSessionReadOnly = errors.New("session is read-only: agent has been deleted")
	// ErrGenerating 上一条回复仍在生成中 (同会话并发拒绝)
	ErrGenerating = sessionsmodel.ErrGenerating
	// ErrNoModel 会话未绑定可用模型
	ErrNoModel = errors.New("no available model: please select a model")
	// ErrInvalidModel 模型不可用 (不存在/禁用/无授权/配置非法)
	ErrInvalidModel = errors.New("model is not available")
)

// AgentRecord Agent 业务视图 (含联表填充的默认模型信息)
type AgentRecord struct {
	*agentsmodel.AiAgents
	// DefaultModelName 默认模型展示名称 (未绑定为空)
	DefaultModelName string
	// DefaultModelValid 默认模型是否有效: 1-有效 (存在且启用), 0-失效
	DefaultModelValid int64
}

// SessionRecord 会话业务视图
type SessionRecord struct {
	*sessionsmodel.AiAgentSessions
}

// MessageRecord 消息业务视图 (content 已解码)
type MessageRecord struct {
	Id         uint64          `json:"id"`
	Role       string          `json:"role"`
	Content    *MessageContent `json:"content"`
	ModelCode  string          `json:"modelCode"`
	CreateTime time.Time       `json:"createTime"`
}

// ToAgentRecord 数据行 -> 业务视图 (按模型 code 批量填充默认模型信息)
func ToAgentRecord(agent *agentsmodel.AiAgents, modelNameByCode map[string]string) *AgentRecord {
	record := &AgentRecord{AiAgents: agent}
	if agent.DefaultModelCode == "" {
		return record
	}
	if name, ok := modelNameByCode[agent.DefaultModelCode]; ok {
		record.DefaultModelName = name
		record.DefaultModelValid = 1
	}
	return record
}

// ToSessionRecord 数据行 -> 业务视图
func ToSessionRecord(session *sessionsmodel.AiAgentSessions) *SessionRecord {
	return &SessionRecord{AiAgentSessions: session}
}

// ToMessageRecord 数据行 -> 业务视图 (解码失败返回解码错误, 由调用方决定降级策略)
func ToMessageRecord(msg *messagesmodel.AiAgentMessages) (*MessageRecord, error) {
	content, err := DecodeMessageContent(msg.Content)
	if err != nil {
		return nil, err
	}
	return &MessageRecord{
		Id:         msg.Id,
		Role:       msg.Role,
		Content:    content,
		ModelCode:  msg.ModelCode,
		CreateTime: msg.CreateTime,
	}, nil
}
