package ai

import (
	"context"
	"net/http"
	"strings"

	"github.com/jzero-io/jzero/core/status"
	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jzero-io/jzero-admin/server/internal/errcodes"
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_agents"
	"github.com/jzero-io/jzero-admin/server/internal/svc"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
)

type UpdateAgent struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewUpdateAgent(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *UpdateAgent {
	return &UpdateAgent{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *UpdateAgent) UpdateAgent(req *types.AgentUpdateRequest) (resp *types.AgentUpdateResponse, err error) {
	// 鉴权: JWT 解析当前用户
	authInfo, err := l.svcCtx.Permission.Current(l.ctx)
	if err != nil {
		return nil, err
	}

	// 参数校验
	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.SystemPrompt) == "" {
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "name 和 systemPrompt 不能为空")
	}

	// 默认模型校验: 须为当前用户可用模型 (非空时); 空串表示解绑
	if req.DefaultModelCode != "" {
		if err = checkAgentModelAvailable(l.ctx, l.svcCtx, authInfo.Uuid, authInfo.RoleUuids, req.DefaultModelCode); err != nil {
			return nil, err
		}
	}

	// 更新 (归属校验在 agentmanager 内: 跨用户访问他人 Agent 返回 ErrAgentNotFound -> 404)
	agent, err := l.svcCtx.AgentManager.UpdateAgent(l.ctx, authInfo.Uuid, req.Uuid, func(agent *ai_agents.AiAgents) {
		agent.Name = req.Name
		agent.Description = req.Description
		agent.SystemPrompt = req.SystemPrompt
		agent.Icon = req.Icon
		agent.DefaultModelCode = req.DefaultModelCode
	})
	if err != nil {
		return nil, mapAgentError(err, "更新智能体失败")
	}

	resp = &types.AgentUpdateResponse{}
	fillAgentRecord(&resp.AiAgentRecord, agent, agentModelNames(l.ctx, l.svcCtx, []string{agent.DefaultModelCode}))
	return resp, nil
}
