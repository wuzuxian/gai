package ai

import (
	"context"
	"net/http"

	"github.com/jzero-io/jzero/core/stores/condition"
	"github.com/jzero-io/jzero/core/status"
	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jzero-io/jzero-admin/server/internal/errcodes"
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_providers"
	"github.com/jzero-io/jzero-admin/server/internal/svc"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
)

type UpdateProviderStatus struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewUpdateProviderStatus(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *UpdateProviderStatus {
	return &UpdateProviderStatus{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *UpdateProviderStatus) UpdateProviderStatus(req *types.ProviderUpdateStatusRequest) (resp *types.ProviderUpdateStatusResponse, err error) {
	// 权限校验: JWT 鉴权 + 管理员角色校验
	isAdmin, err := l.svcCtx.Permission.IsAdmin(l.ctx)
	if err != nil {
		return nil, err
	}
	if !isAdmin {
		return nil, status.ErrorMessage(errcodes.AiForbiddenCode, "仅管理员可访问后台管理接口")
	}

	// status 参数仅允许 0/1
	if req.Status != 0 && req.Status != 1 {
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "status 仅允许 0(禁用)/1(启用)")
	}

	// 存在性校验
	_, err = l.svcCtx.Model.AiProviders.FindOne(l.ctx, nil, uint64(req.Id))
	if err != nil {
		if errors.Is(err, ai_providers.ErrNotFound) {
			return nil, status.ErrorMessage(errcodes.AiNotFoundCode, "模型组不存在")
		}
		return nil, err
	}

	// 局部更新: 仅更新 status 字段 (update_time 随数据库 ON UPDATE CURRENT_TIMESTAMP 自动刷新)
	if err = l.svcCtx.Model.AiProviders.UpdateFieldsByCondition(l.ctx, nil,
		map[string]any{"status": req.Status},
		condition.NewChain().Equal(ai_providers.Id, req.Id).Build()...); err != nil {
		return nil, err
	}

	// 缓存失效: 禁用后运行时侧立即不可用, 已加载实例在下次 LoadModel 时因状态校验失败被拒绝
	l.svcCtx.ModelManager.InvalidateProviderCache(uint64(req.Id))

	resp = &types.ProviderUpdateStatusResponse{
		Id:     req.Id,
		Status: req.Status,
	}
	return
}
