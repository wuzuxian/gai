package ai

import (
	"context"
	"net/http"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jzero-io/jzero-admin/server/internal/svc"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
)

type DeleteAgent struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewDeleteAgent(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *DeleteAgent {
	return &DeleteAgent{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *DeleteAgent) DeleteAgent(req *types.AgentDeleteRequest) (resp *types.AgentDeleteResponse, err error) {
	// 鉴权: JWT 解析当前用户
	authInfo, err := l.svcCtx.Permission.Current(l.ctx)
	if err != nil {
		return nil, err
	}

	// 软删 + 会话只读联动 (历史会话保留可查看, 禁止继续对话)
	if err = l.svcCtx.AgentManager.DeleteAgent(l.ctx, authInfo.Uuid, req.Uuid); err != nil {
		return nil, mapAgentError(err, "删除智能体失败")
	}

	return &types.AgentDeleteResponse{}, nil
}
