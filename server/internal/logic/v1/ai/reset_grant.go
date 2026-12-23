package ai

import (
	"context"
	"net/http"
	"time"

	"github.com/jzero-io/jzero/core/stores/condition"
	"github.com/jzero-io/jzero/core/status"
	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jzero-io/jzero-admin/server/internal/errcodes"
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_model_grants"
	"github.com/jzero-io/jzero-admin/server/internal/svc"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
)

type ResetGrant struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewResetGrant(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *ResetGrant {
	return &ResetGrant{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *ResetGrant) ResetGrant(req *types.GrantResetRequest) (resp *types.GrantResetResponse, err error) {
	// 权限校验: JWT 鉴权 + 管理员角色校验
	isAdmin, err := l.svcCtx.Permission.IsAdmin(l.ctx)
	if err != nil {
		return nil, err
	}
	if !isAdmin {
		return nil, status.ErrorMessage(errcodes.AiForbiddenCode, "仅管理员可访问后台管理接口")
	}

	// 存在性校验
	_, err = l.svcCtx.Model.AiModelGrants.FindOneByUuid(l.ctx, nil, req.Uuid)
	if err != nil {
		if errors.Is(err, ai_model_grants.ErrNotFound) {
			return nil, status.ErrorMessage(errcodes.AiNotFoundCode, "授权记录不存在")
		}
		return nil, err
	}

	// 重置: used_tokens = 0, last_reset_time = NOW() (手动清零已用额度)
	if err = l.svcCtx.Model.AiModelGrants.UpdateFieldsByCondition(l.ctx, nil,
		map[string]any{"used_tokens": 0, "last_reset_time": time.Now()},
		condition.NewChain().Equal(ai_model_grants.Uuid, req.Uuid).Build()...); err != nil {
		return nil, err
	}

	resp = &types.GrantResetResponse{
		Uuid:              req.Uuid,
		UsedMillionTokens: 0,
	}
	return
}
