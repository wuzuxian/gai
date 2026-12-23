package ai

import (
	"context"
	"net/http"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jzero-io/jzero-admin/server/internal/svc"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
)

type GetAgentDetail struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewGetAgentDetail(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *GetAgentDetail {
	return &GetAgentDetail{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *GetAgentDetail) GetAgentDetail(req *types.AgentDetailRequest) (resp *types.AgentDetailResponse, err error) {
	// 鉴权: JWT 解析当前用户
	authInfo, err := l.svcCtx.Permission.Current(l.ctx)
	if err != nil {
		return nil, err
	}

	// 归属校验: 按 uuid + 当前用户查询, 不存在返回 404
	agent, err := l.svcCtx.AgentManager.FindAgent(l.ctx, authInfo.Uuid, req.Uuid)
	if err != nil {
		return nil, mapAgentError(err, "查询智能体详情失败")
	}

	resp = &types.AgentDetailResponse{}
	fillAgentRecord(&resp.AiAgentRecord, agent, agentModelNames(l.ctx, l.svcCtx, []string{agent.DefaultModelCode}))
	if resp.DefaultModelName == "" && agent.DefaultModelCode != "" {
		resp.DefaultModelValid = 0
	}
	return resp, nil
}
