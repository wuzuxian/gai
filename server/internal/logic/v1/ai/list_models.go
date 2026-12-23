package ai

import (
	"context"
	"net/http"
	"time"

	"github.com/bytedance/sonic"
	"github.com/jzero-io/jzero/core/status"
	"github.com/jzero-io/jzero/core/stores/condition"
	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jzero-io/jzero-admin/server/internal/errcodes"
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_models"
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_providers"
	"github.com/jzero-io/jzero-admin/server/internal/svc"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
)

type ListModels struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewListModels(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *ListModels {
	return &ListModels{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *ListModels) ListModels(req *types.ModelListRequest) (resp *types.ModelListResponse, err error) {
	// 权限校验: JWT 鉴权 + 管理员角色校验
	isAdmin, err := l.svcCtx.Permission.IsAdmin(l.ctx)
	if err != nil {
		return nil, err
	}
	if !isAdmin {
		return nil, status.ErrorMessage(errcodes.AiForbiddenCode, "仅管理员可访问后台管理接口")
	}

	// 条件构建: 能力标签走 idx_capabilities 联合索引, 空参数跳过
	chain := condition.NewChain().
		Page(req.Current, req.Size).
		OrderByDesc(ai_models.Id).
		Equal(ai_models.ProviderId, req.ProviderId, condition.WithSkip(req.ProviderId == 0)).
		Like(ai_models.Code, "%"+req.Code+"%", condition.WithSkip(req.Code == "")).
		Like(ai_models.Name, "%"+req.Name+"%", condition.WithSkip(req.Name == "")).
		Equal(ai_models.ApiProtocol, req.ApiProtocol, condition.WithSkip(req.ApiProtocol == ""))
	if req.SupportFunctionCall != nil {
		chain = chain.Equal(ai_models.SupportFunctionCall, *req.SupportFunctionCall)
	}
	if req.SupportThinking != nil {
		chain = chain.Equal(ai_models.SupportThinking, *req.SupportThinking)
	}
	if req.SupportVision != nil {
		chain = chain.Equal(ai_models.SupportVision, *req.SupportVision)
	}
	if req.SupportPrefixCache != nil {
		chain = chain.Equal(ai_models.SupportPrefixCache, *req.SupportPrefixCache)
	}
	if req.Status != nil {
		chain = chain.Equal(ai_models.Status, *req.Status)
	}
	models, total, err := l.svcCtx.Model.AiModels.PageByCondition(l.ctx, nil, chain.Build()...)
	if err != nil {
		return nil, err
	}

	// 联表补充: 批量查询涉及的模型组, 填充 providerCode/providerName
	providerMap := map[uint64]*ai_providers.AiProviders{}
	if len(models) > 0 {
		var providerIds []any
		for _, mdl := range models {
			providerIds = append(providerIds, mdl.ProviderId)
		}
		providers, pErr := l.svcCtx.Model.AiProviders.FindByCondition(l.ctx, nil,
			condition.NewChain().In(ai_providers.Id, providerIds).Build()...)
		if pErr != nil {
			return nil, pErr
		}
		for _, provider := range providers {
			providerMap[provider.Id] = provider
		}
	}

	records := make([]types.AiModelRecord, 0, len(models))
	for _, mdl := range models {
		record := types.AiModelRecord{}
		record.Id = int64(mdl.Id)
		record.ProviderId = int64(mdl.ProviderId)
		if provider, ok := providerMap[mdl.ProviderId]; ok {
			record.ProviderCode = provider.Code
			record.ProviderName = provider.Name
		}
		record.Code = mdl.Code
		record.Name = mdl.Name
		record.ModelName = mdl.ModelName
		record.ApiProtocol = mdl.ApiProtocol
		record.ContextWindow = mdl.ContextWindow
		record.MaxOutputTokens = mdl.MaxOutputTokens
		record.SupportFunctionCall = mdl.SupportFunctionCall
		record.SupportThinking = mdl.SupportThinking
		record.SupportVision = mdl.SupportVision
		record.SupportPrefixCache = mdl.SupportPrefixCache
		record.ServerTools = []string{}
		if mdl.ServerTools != "" && mdl.ServerTools != "null" {
			_ = sonic.UnmarshalString(mdl.ServerTools, &record.ServerTools)
		}
		record.Temperature = mdl.Temperature
		record.TopP = mdl.TopP
		record.ModelOptions = mdl.ModelOptions
		record.Status = mdl.Status
		record.CreateTime = mdl.CreateTime.Format(time.DateTime)
		record.UpdateTime = mdl.UpdateTime.Format(time.DateTime)
		records = append(records, record)
	}

	resp = &types.ModelListResponse{
		Records: records,
		PageResponse: types.PageResponse{
			Current: req.Current,
			Size:    req.Size,
			Total:   total,
		},
	}
	return
}
