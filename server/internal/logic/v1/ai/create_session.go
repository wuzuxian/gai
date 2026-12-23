package ai

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/jzero-io/jzero/core/status"
	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jzero-io/jzero-admin/server/internal/agentmanager"
	"github.com/jzero-io/jzero-admin/server/internal/errcodes"
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_agent_sessions"
	"github.com/jzero-io/jzero-admin/server/internal/svc"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
)

type CreateSession struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewCreateSession(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *CreateSession {
	return &CreateSession{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *CreateSession) CreateSession(req *types.SessionCreateRequest) (resp *types.SessionCreateResponse, err error) {
	// 鉴权: JWT 解析当前用户
	authInfo, err := l.svcCtx.Permission.Current(l.ctx)
	if err != nil {
		return nil, err
	}

	// Agent 归属校验: 按 agentUuid + 当前用户查询, 不存在返回 404
	agent, err := l.svcCtx.AgentManager.FindAgent(l.ctx, authInfo.Uuid, req.AgentUuid)
	if err != nil {
		return nil, mapAgentError(err, "查询智能体失败")
	}

	// 模型确定: 入参优先并校验可用性; 否则取 Agent 默认模型; 两者皆无返回 400
	modelCode := req.ModelCode
	if modelCode == "" {
		modelCode = agent.DefaultModelCode
	}
	if modelCode == "" {
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "智能体未绑定默认模型，请选择模型")
	}
	if err = checkAgentModelAvailable(l.ctx, l.svcCtx, authInfo.Uuid, authInfo.RoleUuids, modelCode); err != nil {
		return nil, err
	}

	// 显式创建会话 (title 初始化为默认值, 首条消息后自动生成)
	session, err := l.svcCtx.AgentManager.CreateSession(l.ctx, &ai_agent_sessions.AiAgentSessions{
		Uuid:      uuid.NewString(),
		AgentUuid: agent.Uuid,
		UserUuid:  authInfo.Uuid,
		ModelCode: modelCode,
		Status:    agentmanager.SessionStatusNormal,
	})
	if err != nil {
		return nil, status.ErrorMessage(errcodes.AiInternalErrorCode, "创建会话失败")
	}

	resp = &types.SessionCreateResponse{}
	fillSessionRecord(&resp.AiSessionRecord, session)
	return resp, nil
}
