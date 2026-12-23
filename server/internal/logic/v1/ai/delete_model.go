package ai

import (
	"context"
	"net/http"

	"github.com/jzero-io/jzero/core/status"
	"github.com/jzero-io/jzero/core/stores/condition"
	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jzero-io/jzero-admin/server/internal/errcodes"
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_model_grants"
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_models"
	"github.com/jzero-io/jzero-admin/server/internal/svc"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
)

type DeleteModel struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewDeleteModel(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *DeleteModel {
	return &DeleteModel{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *DeleteModel) DeleteModel(req *types.ModelDeleteRequest) (resp *types.ModelDeleteResponse, err error) {
	// 权限校验: JWT 鉴权 + 管理员角色校验
	isAdmin, err := l.svcCtx.Permission.IsAdmin(l.ctx)
	if err != nil {
		return nil, err
	}
	if !isAdmin {
		return nil, status.ErrorMessage(errcodes.AiForbiddenCode, "仅管理员可访问后台管理接口")
	}

	// 存在性校验
	mdl, err := l.svcCtx.Model.AiModels.FindOne(l.ctx, nil, uint64(req.Id))
	if err != nil {
		if errors.Is(err, ai_models.ErrNotFound) {
			return nil, status.ErrorMessage(errcodes.AiNotFoundCode, "模型不存在")
		}
		return nil, err
	}

	// 级联清理授权: 删除指向该模型的全部授权记录 (历史调用流水保留作为审计快照)
	if err = l.svcCtx.Model.AiModelGrants.DeleteByCondition(l.ctx, nil, condition.NewChain().
		Equal(ai_model_grants.TargetType, "model").
		Equal(ai_model_grants.TargetId, req.Id).
		Build()...); err != nil {
		return nil, err
	}

	// 删除模型
	if err = l.svcCtx.Model.AiModels.Delete(l.ctx, nil, uint64(req.Id)); err != nil {
		return nil, err
	}

	// 缓存失效
	l.svcCtx.ModelManager.InvalidateCache(mdl.ProviderId, mdl.Id)

	return &types.ModelDeleteResponse{}, nil
}
