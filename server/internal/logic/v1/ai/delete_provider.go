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
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_models"
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_providers"
	"github.com/jzero-io/jzero-admin/server/internal/svc"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
)

type DeleteProvider struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewDeleteProvider(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *DeleteProvider {
	return &DeleteProvider{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *DeleteProvider) DeleteProvider(req *types.ProviderDeleteRequest) (resp *types.ProviderDeleteResponse, err error) {
	// 权限校验: JWT 鉴权 + 管理员角色校验
	isAdmin, err := l.svcCtx.Permission.IsAdmin(l.ctx)
	if err != nil {
		return nil, err
	}
	if !isAdmin {
		return nil, status.ErrorMessage(errcodes.AiForbiddenCode, "仅管理员可访问后台管理接口")
	}

	// 存在性校验
	_, err = l.svcCtx.Model.AiProviders.FindOne(l.ctx, nil, uint64(req.Id))
	if err != nil {
		if errors.Is(err, ai_providers.ErrNotFound) {
			return nil, status.ErrorMessage(errcodes.AiNotFoundCode, "模型组不存在")
		}
		return nil, err
	}

	// 级联约束校验: 组下仍有具体模型时禁止删除
	modelCount, err := l.svcCtx.Model.AiModels.CountByCondition(l.ctx, nil,
		condition.NewChain().Equal(ai_models.ProviderId, req.Id).Build()...)
	if err != nil {
		return nil, err
	}
	if modelCount > 0 {
		return nil, status.ErrorMessage(errcodes.AiConflictCode, "请先删除该模型组下的全部模型")
	}

	// 级联清理授权: 删除指向该模型组的全部授权记录
	if err = l.svcCtx.Model.AiModelGrants.DeleteByCondition(l.ctx, nil, condition.NewChain().
		Equal(ai_model_grants.TargetType, "provider").
		Equal(ai_model_grants.TargetId, req.Id).
		Build()...); err != nil {
		return nil, err
	}

	// 删除模型组
	if err = l.svcCtx.Model.AiProviders.Delete(l.ctx, nil, uint64(req.Id)); err != nil {
		return nil, err
	}

	// 缓存失效
	l.svcCtx.ModelManager.InvalidateProviderCache(uint64(req.Id))

	return &types.ProviderDeleteResponse{}, nil
}
