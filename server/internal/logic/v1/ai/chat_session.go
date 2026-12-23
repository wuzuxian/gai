package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/jzero-io/jzero/core/status"
	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jzero-io/jzero-admin/server/internal/agentmanager"
	"github.com/jzero-io/jzero-admin/server/internal/errcodes"
	"github.com/jzero-io/jzero-admin/server/internal/svc"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
)

type ChatSession struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
	w      http.ResponseWriter
}

func NewChatSession(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request, w http.ResponseWriter) *ChatSession {
	return &ChatSession{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
		w:      w,
	}
}

// ChatSession 对话接口: 同步校验阶段失败返回 JSON 错误响应; 编排阶段以 SSE 事件流输出 (text/event-stream)
func (l *ChatSession) ChatSession(req *types.SessionChatRequest) (resp *types.SessionChatResponse, err error) {
	// 鉴权: JWT 解析当前用户与角色
	authInfo, err := l.svcCtx.Permission.Current(l.ctx)
	if err != nil {
		return nil, err
	}

	// 参数校验
	if req.Message == "" {
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "消息内容不能为空")
	}

	// 编排入口 (agentmanager 内完成: 会话/Agent 归属与状态校验、并发拒绝、模型确定与授权配额校验)
	events, _, err := l.svcCtx.AgentManager.Chat(l.ctx, authInfo.Uuid, agentmanager.ChatInput{
		SessionUUID: req.Uuid,
		Message:     req.Message,
		ModelCode:   req.ModelCode,
		RoleUUIDs:   authInfo.RoleUuids,
	})
	if err != nil {
		return nil, mapAgentError(err, "对话请求失败")
	}

	// SSE 流式输出: 逐事件写出并 Flush (前端 fetch ReadableStream 消费)
	l.w.Header().Set("Content-Type", "text/event-stream")
	l.w.Header().Set("Cache-Control", "no-cache")
	l.w.Header().Set("Connection", "keep-alive")
	l.w.Header().Set("X-Accel-Buffering", "no")
	flusher, ok := l.w.(http.Flusher)
	if !ok {
		return nil, fmt.Errorf("streaming unsupported")
	}
	l.w.WriteHeader(http.StatusOK)
	flusher.Flush()

	for event := range events {
		data, jsonErr := json.Marshal(event)
		if jsonErr != nil {
			continue
		}
		if _, writeErr := fmt.Fprintf(l.w, "data: %s\n\n", data); writeErr != nil {
			// 客户端断开: 停止消费, agentmanager 内 defer 复位 generating
			l.Logger.Errorf("agentmanager: sse write failed, session=%s: %v", req.Uuid, writeErr)
			break
		}
		flusher.Flush()
	}

	// SSE 流已手动写出, 返回 nil (handler 不再写 JSON)
	return nil, nil
}
