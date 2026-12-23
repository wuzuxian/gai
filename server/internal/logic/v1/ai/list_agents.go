package ai

import (
	"context"
	"net/http"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jzero-io/jzero-admin/server/internal/agentmanager"
	"github.com/jzero-io/jzero-admin/server/internal/svc"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
)

type ListAgents struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewListAgents(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *ListAgents {
	return &ListAgents{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *ListAgents) ListAgents(req *types.AgentListRequest) (resp *types.AgentListResponse, err error) {
	// 鉴权: JWT 解析当前用户
	authInfo, err := l.svcCtx.Permission.Current(l.ctx)
	if err != nil {
		return nil, err
	}

	// 分页查询当前用户的 Agent 列表 (强制 user_uuid 隔离, update_time 倒序)
	list, total, err := l.svcCtx.AgentManager.ListAgents(l.ctx, authInfo.Uuid, agentmanager.AgentListFilter{
		Name:        req.Name,
		Description: req.Description,
		Page:        int64(req.Current),
		Size:        int64(req.Size),
	})
	if err != nil {
		return nil, mapAgentError(err, "查询智能体列表失败")
	}

	// 联表补充: 默认模型名称 + 会话数量
	codes := make([]string, 0, len(list))
	uuids := make([]string, 0, len(list))
	for _, agent := range list {
		if agent.DefaultModelCode != "" {
			codes = append(codes, agent.DefaultModelCode)
		}
		uuids = append(uuids, agent.Uuid)
	}
	modelNames := agentModelNames(l.ctx, l.svcCtx, codes)
	sessionCounts := agentSessionCounts(l.ctx, l.svcCtx, uuids)

	records := make([]types.AiAgentRecord, 0, len(list))
	for _, agent := range list {
		record := types.AiAgentRecord{}
		fillAgentRecord(&record, agent, modelNames)
		if record.DefaultModelName == "" && agent.DefaultModelCode != "" {
			// 模型已删除/禁用: defaultModelValid=0, 前端标红提示
			record.DefaultModelValid = 0
		}
		record.SessionCount = sessionCounts[agent.Uuid]
		records = append(records, record)
	}

	resp = &types.AgentListResponse{
		Records: records,
	}
	resp.Current = req.Current
	resp.Size = req.Size
	resp.Total = total
	return resp, nil
}
