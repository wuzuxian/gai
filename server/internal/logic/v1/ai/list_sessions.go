package ai

import (
	"context"
	"net/http"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jzero-io/jzero-admin/server/internal/agentmanager"
	"github.com/jzero-io/jzero-admin/server/internal/svc"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
)

type ListSessions struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewListSessions(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *ListSessions {
	return &ListSessions{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *ListSessions) ListSessions(req *types.SessionListRequest) (resp *types.SessionListResponse, err error) {
	// 鉴权: JWT 解析当前用户
	authInfo, err := l.svcCtx.Permission.Current(l.ctx)
	if err != nil {
		return nil, err
	}

	// Agent 归属校验
	if _, err = l.svcCtx.AgentManager.FindAgent(l.ctx, authInfo.Uuid, req.AgentUuid); err != nil {
		return nil, mapAgentError(err, "查询智能体失败")
	}

	// 分页查询会话列表 (强制 user_uuid + agent_uuid 隔离, update_time 倒序)
	list, total, err := l.svcCtx.AgentManager.ListSessions(l.ctx, authInfo.Uuid, agentmanager.SessionListFilter{
		AgentUuid: req.AgentUuid,
		Title:     req.Title,
		Page:      int64(req.Current),
		Size:      int64(req.Size),
	})
	if err != nil {
		return nil, mapAgentError(err, "查询会话列表失败")
	}

	records := make([]types.AiSessionRecord, 0, len(list))
	for _, session := range list {
		record := types.AiSessionRecord{}
		fillSessionRecord(&record, session)
		records = append(records, record)
	}

	resp = &types.SessionListResponse{
		Records: records,
	}
	resp.Current = req.Current
	resp.Size = req.Size
	resp.Total = total
	return resp, nil
}
