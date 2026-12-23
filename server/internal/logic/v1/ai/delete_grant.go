package ai

import (
	"context"
	"net/http"

	"github.com/jzero-io/jzero/core/stores/condition"
	"github.com/jzero-io/jzero/core/status"
	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jzero-io/jzero-admin/server/internal/errcodes"
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_model_grants"
	"github.com/jzero-io/jzero-admin/server/internal/svc"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
)

type DeleteGrant struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewDeleteGrant(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *DeleteGrant {
	return &DeleteGrant{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *DeleteGrant) DeleteGrant(req *types.GrantDeleteRequest) (resp *types.GrantDeleteResponse, err error) {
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

	// 物理删除: 撤销后运行时侧该授权立即失效 (历史调用流水保留)
	if err = l.svcCtx.Model.AiModelGrants.DeleteByCondition(l.ctx, nil,
		condition.NewChain().Equal(ai_model_grants.Uuid, req.Uuid).Build()...); err != nil {
		return nil, err
	}

	return &types.GrantDeleteResponse{}, nil
}
