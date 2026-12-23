package ai

import (
	"context"
	"net/http"
	"strings"

	"github.com/jzero-io/jzero/core/status"
	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jzero-io/jzero-admin/server/internal/errcodes"
	"github.com/jzero-io/jzero-admin/server/internal/svc"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
)

type RenameSession struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewRenameSession(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *RenameSession {
	return &RenameSession{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *RenameSession) RenameSession(req *types.SessionRenameRequest) (resp *types.SessionRenameResponse, err error) {
	// 鉴权: JWT 解析当前用户
	authInfo, err := l.svcCtx.Permission.Current(l.ctx)
	if err != nil {
		return nil, err
	}

	// 参数校验
	if strings.TrimSpace(req.Title) == "" {
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "标题不能为空")
	}

	// 改名 (归属校验在 agentmanager 内; 改名后自动标题逻辑不再覆盖)
	if _, err = l.svcCtx.AgentManager.RenameSession(l.ctx, authInfo.Uuid, req.Uuid, req.Title); err != nil {
		return nil, mapAgentError(err, "重命名会话失败")
	}

	return &types.SessionRenameResponse{
		Uuid:  req.Uuid,
		Title: req.Title,
	}, nil
}
