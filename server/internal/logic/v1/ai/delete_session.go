package ai

import (
	"context"
	"net/http"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jzero-io/jzero-admin/server/internal/svc"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
)

type DeleteSession struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewDeleteSession(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *DeleteSession {
	return &DeleteSession{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *DeleteSession) DeleteSession(req *types.SessionDeleteRequest) (resp *types.SessionDeleteResponse, err error) {
	// 鉴权: JWT 解析当前用户
	authInfo, err := l.svcCtx.Permission.Current(l.ctx)
	if err != nil {
		return nil, err
	}

	// 软删会话 (消息记录保留, 随会话不可见)
	if err = l.svcCtx.AgentManager.DeleteSession(l.ctx, authInfo.Uuid, req.Uuid); err != nil {
		return nil, mapAgentError(err, "删除会话失败")
	}

	return &types.SessionDeleteResponse{}, nil
}
