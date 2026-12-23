package ai

import (
	"context"
	"net/http"
	"time"

	"github.com/jzero-io/jzero/core/status"
	"github.com/jzero-io/jzero/core/stores/condition"
	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jzero-io/jzero-admin/server/internal/errcodes"
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_models"
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_providers"
	"github.com/jzero-io/jzero-admin/server/internal/svc"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
)

type ListProviders struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewListProviders(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *ListProviders {
	return &ListProviders{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *ListProviders) ListProviders(req *types.ProviderListRequest) (resp *types.ProviderListResponse, err error) {
	// 权限校验: JWT 鉴权 + 管理员角色校验
	isAdmin, err := l.svcCtx.Permission.IsAdmin(l.ctx)
	if err != nil {
		return nil, err
	}
	if !isAdmin {
		return nil, status.ErrorMessage(errcodes.AiForbiddenCode, "仅管理员可访问后台管理接口")
	}

	// 条件构建: code/name 模糊匹配, driver/status 精确匹配, 空参数跳过
	chain := condition.NewChain().
		Page(req.Current, req.Size).
		OrderByDesc(ai_providers.Id).
		Like(ai_providers.Code, "%"+req.Code+"%", condition.WithSkip(req.Code == "")).
		Like(ai_providers.Name, "%"+req.Name+"%", condition.WithSkip(req.Name == "")).
		Equal(ai_providers.Driver, req.Driver, condition.WithSkip(req.Driver == ""))
	if req.Status != nil {
		chain = chain.Equal(ai_providers.Status, *req.Status)
	}
	providers, total, err := l.svcCtx.Model.AiProviders.PageByCondition(l.ctx, nil, chain.Build()...)
	if err != nil {
		return nil, err
	}

	// 模型数量联表统计: 按 provider_id 批量查询 ai_models 计数, 避免循环查库
	modelCountMap := map[uint64]int64{}
	if len(providers) > 0 {
		var providerIds []any
		for _, provider := range providers {
			providerIds = append(providerIds, provider.Id)
		}
		models, mErr := l.svcCtx.Model.AiModels.FindFieldsByCondition(l.ctx, nil,
			[]condition.Field{ai_models.Id, ai_models.ProviderId},
			condition.NewChain().In(ai_models.ProviderId, providerIds).Build()...)
		if mErr != nil {
			return nil, mErr
		}
		for _, mdl := range models {
			modelCountMap[mdl.ProviderId]++
		}
	}

	records := make([]types.AiProviderRecord, 0, len(providers))
	for _, provider := range providers {
		record := types.AiProviderRecord{}
		record.Id = int64(provider.Id)
		record.Code = provider.Code
		record.Name = provider.Name
		record.Driver = provider.Driver
		record.BaseUrl = provider.BaseUrl
		record.ApiKey = l.svcCtx.Crypto.Mask(l.svcCtx.Crypto.Decrypt(provider.ApiKey))
		record.ExtraAuth = provider.ExtraAuth
		record.TimeoutSec = provider.TimeoutSec
		record.CustomHeaders = provider.CustomHeaders
		record.ProviderOptions = provider.ProviderOptions
		record.Status = provider.Status
		record.ModelCount = modelCountMap[provider.Id]
		record.CreateTime = provider.CreateTime.Format(time.DateTime)
		record.UpdateTime = provider.UpdateTime.Format(time.DateTime)
		records = append(records, record)
	}

	resp = &types.ProviderListResponse{
		Records: records,
		PageResponse: types.PageResponse{
			Current: req.Current,
			Size:    req.Size,
			Total:   total,
		},
	}
	return
}
