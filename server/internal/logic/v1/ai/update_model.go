package ai

import (
	"context"
	"net/http"
	"time"

	"github.com/bytedance/sonic"
	"github.com/jzero-io/jzero/core/status"
	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jzero-io/jzero-admin/server/internal/errcodes"
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_models"
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_providers"
	"github.com/jzero-io/jzero-admin/server/internal/svc"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
)

type UpdateModel struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewUpdateModel(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *UpdateModel {
	return &UpdateModel{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *UpdateModel) UpdateModel(req *types.ModelUpdateRequest) (resp *types.ModelUpdateResponse, err error) {
	// 权限校验: JWT 鉴权 + 管理员角色校验
	isAdmin, err := l.svcCtx.Permission.IsAdmin(l.ctx)
	if err != nil {
		return nil, err
	}
	if !isAdmin {
		return nil, status.ErrorMessage(errcodes.AiForbiddenCode, "仅管理员可访问后台管理接口")
	}

	// 存在性校验
	record, err := l.svcCtx.Model.AiModels.FindOne(l.ctx, nil, uint64(req.Id))
	if err != nil {
		if errors.Is(err, ai_models.ErrNotFound) {
			return nil, status.ErrorMessage(errcodes.AiNotFoundCode, "模型不存在")
		}
		return nil, err
	}

	// 参数校验
	if req.Name == "" || req.ModelName == "" {
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "name、modelName 不能为空")
	}
	if req.Temperature != nil && *req.Temperature != -1 && (*req.Temperature < 0 || *req.Temperature > 2) {
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "temperature 越界 (非 -1 时必须在 0~2)")
	}
	if req.TopP != nil && *req.TopP != -1 && (*req.TopP < 0 || *req.TopP > 1) {
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "topP 越界 (非 -1 时必须在 0~1)")
	}

	// 模型组校验: 变更 providerId/apiProtocol 时重新执行组合合法性校验 (附录 A)
	if req.ProviderId != nil && *req.ProviderId > 0 && *req.ProviderId != int64(record.ProviderId) {
		if _, err = l.svcCtx.Model.AiProviders.FindOne(l.ctx, nil, uint64(*req.ProviderId)); err != nil {
			if errors.Is(err, ai_providers.ErrNotFound) {
				return nil, status.ErrorMessage(errcodes.AiNotFoundCode, "所属模型组不存在")
			}
			return nil, err
		}
		record.ProviderId = uint64(*req.ProviderId)
	}
	provider, err := l.svcCtx.Model.AiProviders.FindOne(l.ctx, nil, record.ProviderId)
	if err != nil {
		return nil, err
	}
	if req.ApiProtocol != "" {
		record.ApiProtocol = req.ApiProtocol
	}
	switch provider.Driver {
	case "ark":
		if record.ApiProtocol != "default" && record.ApiProtocol != "responses" {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "driver [ark] 仅支持 apiProtocol default/responses")
		}
	case "openai":
		if record.ApiProtocol != "responses" && record.ApiProtocol != "chat" {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "driver [openai] 仅支持 apiProtocol responses/chat")
		}
	case "claude", "deepseek", "gemini", "qwen":
		if record.ApiProtocol != "default" {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "driver ["+provider.Driver+"] 仅支持 apiProtocol default")
		}
	default:
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "模型组 driver ["+provider.Driver+"] 非法")
	}

	// 全量更新: code 不可修改 (运行时按其检索授权); 可选字段未传 (null) 时保留数据库原值;
	// modelOptions 传空串保持不变, 传合法 JSON 字符串则整体覆盖
	record.Name = req.Name
	record.ModelName = req.ModelName
	if req.ContextWindow != nil {
		record.ContextWindow = *req.ContextWindow
	}
	if req.MaxOutputTokens != nil {
		record.MaxOutputTokens = *req.MaxOutputTokens
	}
	if req.SupportFunctionCall != nil {
		record.SupportFunctionCall = *req.SupportFunctionCall
	}
	if req.SupportThinking != nil {
		record.SupportThinking = *req.SupportThinking
	}
	if req.SupportVision != nil {
		record.SupportVision = *req.SupportVision
	}
	if req.SupportPrefixCache != nil {
		record.SupportPrefixCache = *req.SupportPrefixCache
	}
	if req.ServerTools != nil {
		serverTools, marshalErr := sonic.MarshalString(req.ServerTools)
		if marshalErr != nil {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "serverTools 序列化失败")
		}
		record.ServerTools = serverTools
	}
	if req.Temperature != nil {
		record.Temperature = *req.Temperature
	}
	if req.TopP != nil {
		record.TopP = *req.TopP
	}
	if req.ModelOptions != "" {
		var modelOptionsMap map[string]any
		if err = sonic.UnmarshalString(req.ModelOptions, &modelOptionsMap); err != nil {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "modelOptions 必须是合法的 JSON 对象字符串")
		}
		if record.ModelOptions, err = sonic.MarshalString(modelOptionsMap); err != nil {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "modelOptions 序列化失败")
		}
	}
	if req.Status != nil {
		record.Status = *req.Status
	}
	// 显式刷新版本时间戳 (运行时实例缓存按 update_time 判定重建)
	record.UpdateTime = time.Now()
	if err = l.svcCtx.Model.AiModels.Update(l.ctx, nil, record); err != nil {
		return nil, err
	}

	// 缓存失效 (关键): 下一次 LoadModel 立即重建实例
	l.svcCtx.ModelManager.InvalidateCache(record.ProviderId, record.Id)

	resp = &types.ModelUpdateResponse{}
	resp.Id = int64(record.Id)
	resp.ProviderId = int64(provider.Id)
	resp.ProviderCode = provider.Code
	resp.ProviderName = provider.Name
	resp.Code = record.Code
	resp.Name = record.Name
	resp.ModelName = record.ModelName
	resp.ApiProtocol = record.ApiProtocol
	resp.ContextWindow = record.ContextWindow
	resp.MaxOutputTokens = record.MaxOutputTokens
	resp.SupportFunctionCall = record.SupportFunctionCall
	resp.SupportThinking = record.SupportThinking
	resp.SupportVision = record.SupportVision
	resp.SupportPrefixCache = record.SupportPrefixCache
	resp.ServerTools = []string{}
	_ = sonic.UnmarshalString(record.ServerTools, &resp.ServerTools)
	resp.Temperature = record.Temperature
	resp.TopP = record.TopP
	resp.ModelOptions = record.ModelOptions
	resp.Status = record.Status
	resp.CreateTime = record.CreateTime.Format(time.DateTime)
	resp.UpdateTime = record.UpdateTime.Format(time.DateTime)
	return
}
