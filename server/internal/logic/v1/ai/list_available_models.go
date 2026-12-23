package ai

import (
	"context"
	"net/http"
	"time"

	"github.com/bytedance/sonic"
	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jzero-io/jzero-admin/server/internal/svc"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
)

type ListAvailableModels struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewListAvailableModels(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *ListAvailableModels {
	return &ListAvailableModels{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *ListAvailableModels) ListAvailableModels(req *types.AvailableModelsRequest) (resp *types.AvailableModelsResponse, err error) {
	// 鉴权: JWT 解析当前用户 userUUID 与所属角色 roleUUIDs
	authInfo, err := l.svcCtx.Permission.Current(l.ctx)
	if err != nil {
		return nil, err
	}

	// 优先级去重查询: 个人指定模型(1) > 个人指定模型组(2) > 角色指定模型(3) > 角色指定模型组(4),
	// 同模型多条授权按优先级 + 剩余额度取最优; 单位换算 (百万 Token) 在 AvailableModel 封装层完成
	availableModels, err := l.svcCtx.ModelManager.GetAvailableModels(l.ctx, authInfo.Uuid, authInfo.RoleUuids)
	if err != nil {
		return nil, err
	}

	// expireTime 空串表示永久有效
	models := make([]types.AvailableModelRecord, 0, len(availableModels))
	for _, available := range availableModels {
		record := types.AvailableModelRecord{}
		record.ModelId = int64(available.ModelId)
		record.ModelCode = available.ModelCode
		record.ModelName = available.ModelName
		record.ProviderId = int64(available.ProviderId)
		record.ProviderCode = available.ProviderCode
		record.ProviderName = available.ProviderName
		record.Driver = available.Driver
		record.ApiProtocol = available.ApiProtocol
		record.ContextWindow = available.ContextWindow
		record.MaxOutputTokens = available.MaxOutputTokens
		record.SupportFunctionCall = available.SupportFunctionCall
		record.SupportThinking = available.SupportThinking
		record.SupportVision = available.SupportVision
		record.SupportPrefixCache = available.SupportPrefixCache
		record.ServerTools = []string{}
		if available.ServerTools != "" && available.ServerTools != "null" {
			_ = sonic.UnmarshalString(available.ServerTools, &record.ServerTools)
		}
		record.GrantId = int64(available.GrantId)
		record.GrantUuid = available.GrantUuid
		record.GrantSource = available.GrantSource
		record.TargetType = available.TargetType
		record.QuotaMillionTokens = available.QuotaMillionTokens
		record.UsedMillionTokens = available.UsedMillionTokens
		record.RemainingMillionTokens = available.RemainingMillionTokens
		record.IsAvailable = available.IsAvailable
		record.ResetPolicy = available.ResetPolicy
		if available.ExpireTime.Valid {
			record.ExpireTime = available.ExpireTime.Time.Format(time.DateTime)
		}
		models = append(models, record)
	}

	resp = &types.AvailableModelsResponse{
		Models: models,
	}
	return
}
