package modelmanager

import (
	"context"
	"errors"
	"fmt"

	"github.com/bytedance/sonic"
	"github.com/cloudwego/eino/components/model"
	"github.com/zeromicro/go-zero/core/logx"

	grantsmodel "github.com/jzero-io/jzero-admin/server/internal/model/ai_model_grants"
	usagemodel "github.com/jzero-io/jzero-admin/server/internal/model/ai_model_usage_logs"
	modelsmodel "github.com/jzero-io/jzero-admin/server/internal/model/ai_models"
	providersmodel "github.com/jzero-io/jzero-admin/server/internal/model/ai_providers"
	"github.com/jzero-io/jzero-admin/server/internal/utils"
)

// ErrNoGrant 无有效授权
var ErrNoGrant = errors.New("no valid model grant")

// ModelManager 动态模型管理器 (需求文档 1.1):
// GetModelForUser -> 校验授权/配额 -> 查实例缓存(按 update_time 版本戳) -> 工厂实例化 -> 计费装饰器包装
type ModelManager struct {
	grantsModel    grantsmodel.AiModelGrantsModel
	modelsModel    modelsmodel.AiModelsModel
	providersModel providersmodel.AiProvidersModel
	usageModel     usagemodel.AiModelUsageLogsModel
	crypto         *utils.Crypto
	recorder       UsageRecorder
	cache          *instanceCache
	buildConfig    BuildModelConfig
}

// NewModelManager 创建模型管理器
func NewModelManager(
	grantsModel grantsmodel.AiModelGrantsModel,
	modelsModel modelsmodel.AiModelsModel,
	providersModel providersmodel.AiProvidersModel,
	usageModel usagemodel.AiModelUsageLogsModel,
	crypto *utils.Crypto,
	buildConfig BuildModelConfig,
) *ModelManager {
	return &ModelManager{
		grantsModel:    grantsModel,
		modelsModel:    modelsModel,
		providersModel: providersModel,
		usageModel:     usageModel,
		crypto:         crypto,
		recorder:       NewUsageRecorder(grantsModel, usageModel, 1024),
		cache:          newInstanceCache(),
		buildConfig:    buildConfig,
	}
}

// Close 优雅关闭 (等待用量记录落库完成)
func (m *ModelManager) Close() {
	m.recorder.Close()
}

// GetAvailableModels 查询当前用户可用的所有模型列表、能力矩阵及剩余百万Token额度 (需求文档 4.2)
func (m *ModelManager) GetAvailableModels(ctx context.Context, userUUID string, roleUUIDs []string) ([]*AvailableModel, error) {
	rows, err := m.grantsModel.FindAvailableModels(ctx, nil, userUUID, roleUUIDs)
	if err != nil {
		return nil, err
	}
	resp := make([]*AvailableModel, 0, len(rows))
	for _, row := range rows {
		resp = append(resp, &AvailableModel{
			AvailableModel:         *row,
			QuotaMillionTokens:     utils.TokensToMillion(row.QuotaTokens),
			UsedMillionTokens:      utils.TokensToMillion(row.UsedTokens),
			RemainingMillionTokens: utils.TokensToMillion(row.RemainingTokens),
		})
	}
	return resp, nil
}

// GetModelForUser 获取当前用户可用的模型实例 (已包装计费装饰器).
// 无有效授权返回 ErrNoGrant; 配额超限返回 *QuotaExceededError
func (m *ModelManager) GetModelForUser(ctx context.Context, userUUID string, roleUUIDs []string, modelCode string, opts *ModelOptions) (*QuotaTrackedModel, error) {
	grant, err := m.grantsModel.FindAvailableModelByCode(ctx, nil, userUUID, roleUUIDs, modelCode)
	if err != nil {
		if errors.Is(err, grantsmodel.ErrNotFound) {
			return nil, fmt.Errorf("model [%s]: %w", modelCode, ErrNoGrant)
		}
		return nil, err
	}
	if grant.IsAvailable != 1 {
		return nil, &QuotaExceededError{
			ModelCode:  grant.ModelCode,
			UsedTokens: grant.UsedTokens,
			Quota:      grant.QuotaTokens,
		}
	}

	loaded, am, err := m.LoadModel(ctx, grant.ProviderId, grant.ModelId)
	if err != nil {
		return nil, err
	}

	return &QuotaTrackedModel{
		inner:  am,
		loaded: loaded,
		grant: &ModelGrantRecord{
			ID:          grant.GrantId,
			UUID:        grant.GrantUuid,
			SubjectType: grant.GrantSource,
			TargetType:  grant.TargetType,
			QuotaTokens: grant.QuotaTokens,
			UsedTokens:  grant.UsedTokens,
		},
		userUUID:  userUUID,
		agentCode: opts.AgentCode,
		sessionID: opts.SessionID,
		recorder:  m.recorder,
	}, nil
}

// LoadModel 加载提供商 + 模型组合快照并实例化:
// 缓存命中且版本戳一致时直接复用, 否则经 Registry 工厂重建 (需求文档 1.1 第2-4步)
func (m *ModelManager) LoadModel(ctx context.Context, providerID, modelID uint64) (*LoadedModel, model.AgenticModel, error) {
	provider, err := m.providersModel.FindOne(ctx, nil, providerID)
	if err != nil {
		return nil, nil, fmt.Errorf("provider [%d] not found: %v", providerID, err)
	}
	if provider.Status != 1 {
		return nil, nil, fmt.Errorf("provider [%s] is disabled", provider.Code)
	}
	mdl, err := m.modelsModel.FindOne(ctx, nil, modelID)
	if err != nil {
		return nil, nil, fmt.Errorf("model [%d] not found: %v", modelID, err)
	}
	if mdl.Status != 1 {
		return nil, nil, fmt.Errorf("model [%s] is disabled", mdl.Code)
	}

	loaded := m.buildLoadedModel(provider, mdl)

	// 版本时间戳校验: 模型/提供商任一侧 update_time 变化即重建实例
	if am, ok := m.cache.get(providerID, modelID, loaded.VersionAt); ok {
		return loaded, am, nil
	}
	am, err := BuildModel(ctx, loaded, m.buildConfig)
	if err != nil {
		return nil, nil, err
	}
	m.cache.set(providerID, modelID, loaded.VersionAt, am)
	return loaded, am, nil
}

// GetProbeModel 管理端连通性探针测试用: 加载原生模型实例, 无配额拦截 (需求文档 4.1 模型测试接口)
func (m *ModelManager) GetProbeModel(ctx context.Context, providerID, modelID uint64) (model.AgenticModel, *LoadedModel, error) {
	loaded, am, err := m.LoadModel(ctx, providerID, modelID)
	if err != nil {
		return nil, nil, err
	}
	return am, loaded, nil
}

// InvalidateCache 管理端修改模型后主动失效缓存 (不调用也会因版本戳变化自动重建)
func (m *ModelManager) InvalidateCache(providerID, modelID uint64) {
	m.cache.invalidate(providerID, modelID)
}

// InvalidateProviderCache 提供商配置变更时整体失效
func (m *ModelManager) InvalidateProviderCache(providerID uint64) {
	m.cache.invalidateProvider(providerID)
}

// buildLoadedModel 数据库行 -> LoadedModel 快照 (解密 api_key, 解析 JSON 字段)
func (m *ModelManager) buildLoadedModel(provider *providersmodel.AiProviders, mdl *modelsmodel.AiModels) *LoadedModel {
	loaded := &LoadedModel{
		ProviderID:        provider.Id,
		ProviderCode:      provider.Code,
		ProviderName:      provider.Name,
		Driver:            provider.Driver,
		BaseURL:           provider.BaseUrl,
		APIKey:            m.crypto.Decrypt(provider.ApiKey),
		TimeoutSec:        provider.TimeoutSec,
		UpstreamModelName: mdl.ModelName,
		ModelID:           mdl.Id,
		ModelCode:         mdl.Code,
		ModelName:         mdl.Name,
		ApiProtocol:       mdl.ApiProtocol,
		ContextWindow:     mdl.ContextWindow,
		MaxOutputTokens:   mdl.MaxOutputTokens,
		Temperature:       mdl.Temperature,
		TopP:              mdl.TopP,
		ExtraAuth:         parseJSONMap(provider.ExtraAuth),
		ProviderOptions:   parseJSONMap(provider.ProviderOptions),
		ModelOptions:      parseJSONMap(mdl.ModelOptions),
		CustomHeaders:     map[string]string{},
		ServerTools:       []string{},
		// 版本戳取提供商与模型更新时间的较大值
		VersionAt: provider.UpdateTime,
	}
	if mdl.UpdateTime.After(loaded.VersionAt) {
		loaded.VersionAt = mdl.UpdateTime
	}

	if headers := parseStringMap(loaded.ExtraAuth["custom_headers"]); headers != nil {
		// 兼容把 headers 放在 extra_auth 中的存量配置
		loaded.CustomHeaders = headers
	}
	if headers := parseStringMap(loaded.ProviderOptions["custom_headers"]); headers != nil {
		loaded.CustomHeaders = headers
	}
	if raw := provider.CustomHeaders; raw != "" && raw != "null" {
		headers := map[string]string{}
		if err := sonic.Unmarshal([]byte(raw), &headers); err == nil && len(headers) > 0 {
			loaded.CustomHeaders = headers
		}
	}
	if raw := mdl.ServerTools; raw != "" && raw != "null" {
		tools := []string{}
		if err := sonic.Unmarshal([]byte(raw), &tools); err == nil {
			loaded.ServerTools = tools
		}
	}
	return loaded
}

func parseJSONMap(raw string) map[string]any {
	result := map[string]any{}
	if raw == "" || raw == "null" {
		return result
	}
	if err := sonic.Unmarshal([]byte(raw), &result); err != nil {
		logx.Errorf("modelmanager: parse json map failed: %v", err)
	}
	return result
}

func parseStringMap(v any) map[string]string {
	if m, ok := v.(map[string]any); ok {
		result := make(map[string]string, len(m))
		for k, item := range m {
			if s, ok := item.(string); ok {
				result[k] = s
			}
		}
		return result
	}
	return nil
}
