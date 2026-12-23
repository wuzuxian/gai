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

type CreateModel struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewCreateModel(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *CreateModel {
	return &CreateModel{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *CreateModel) CreateModel(req *types.ModelCreateRequest) (resp *types.ModelCreateResponse, err error) {
	// 权限校验: JWT 鉴权 + 管理员角色校验
	isAdmin, err := l.svcCtx.Permission.IsAdmin(l.ctx)
	if err != nil {
		return nil, err
	}
	if !isAdmin {
		return nil, status.ErrorMessage(errcodes.AiForbiddenCode, "仅管理员可访问后台管理接口")
	}

	// 参数校验
	if req.ProviderId <= 0 || req.Code == "" || req.Name == "" || req.ModelName == "" {
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "providerId、code、name、modelName 不能为空")
	}
	if req.Temperature != -1 && (req.Temperature < 0 || req.Temperature > 2) {
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "temperature 越界 (非 -1 时必须在 0~2)")
	}
	if req.TopP != -1 && (req.TopP < 0 || req.TopP > 1) {
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "topP 越界 (非 -1 时必须在 0~1)")
	}

	// 模型组校验: 存在性 + driver 与 apiProtocol 合法组合 (附录 A)
	provider, err := l.svcCtx.Model.AiProviders.FindOne(l.ctx, nil, uint64(req.ProviderId))
	if err != nil {
		if errors.Is(err, ai_providers.ErrNotFound) {
			return nil, status.ErrorMessage(errcodes.AiNotFoundCode, "所属模型组不存在")
		}
		return nil, err
	}
	if req.ApiProtocol == "" {
		req.ApiProtocol = "default"
	}
	switch provider.Driver {
	case "ark":
		if req.ApiProtocol != "default" && req.ApiProtocol != "responses" {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "driver [ark] 仅支持 apiProtocol default/responses")
		}
	case "openai":
		if req.ApiProtocol != "responses" && req.ApiProtocol != "chat" {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "driver [openai] 仅支持 apiProtocol responses/chat")
		}
	case "claude", "deepseek", "gemini", "qwen":
		if req.ApiProtocol != "default" {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "driver ["+provider.Driver+"] 仅支持 apiProtocol default")
		}
	default:
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "模型组 driver ["+provider.Driver+"] 非法")
	}

	// 唯一性校验: code 全局唯一
	_, err = l.svcCtx.Model.AiModels.FindOneByCode(l.ctx, nil, req.Code)
	if err == nil {
		return nil, status.ErrorMessage(errcodes.AiConflictCode, "模型 code ["+req.Code+"] 已存在")
	} else if !errors.Is(err, ai_models.ErrNotFound) {
		return nil, err
	}

	// JSON 字段序列化: serverTools -> json 数组列; modelOptions 为 JSON 对象字符串, 校验规范化后入库
	serverTools := "[]"
	if len(req.ServerTools) > 0 {
		serverTools, err = sonic.MarshalString(req.ServerTools)
		if err != nil {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "serverTools 序列化失败")
		}
	}
	modelOptions := "{}"
	if req.ModelOptions != "" {
		var modelOptionsMap map[string]any
		if err = sonic.UnmarshalString(req.ModelOptions, &modelOptionsMap); err != nil {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "modelOptions 必须是合法的 JSON 对象字符串")
		}
		modelOptions, err = sonic.MarshalString(modelOptionsMap)
		if err != nil {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "modelOptions 序列化失败")
		}
	}

	// 落库
	data := &ai_models.AiModels{
		ProviderId:          uint64(req.ProviderId),
		Code:                req.Code,
		Name:                req.Name,
		ModelName:           req.ModelName,
		ApiProtocol:         req.ApiProtocol,
		ContextWindow:       req.ContextWindow,
		MaxOutputTokens:     req.MaxOutputTokens,
		SupportFunctionCall: req.SupportFunctionCall,
		SupportThinking:     req.SupportThinking,
		SupportVision:       req.SupportVision,
		SupportPrefixCache:  req.SupportPrefixCache,
		ServerTools:         serverTools,
		Temperature:         req.Temperature,
		TopP:                req.TopP,
		ModelOptions:        modelOptions,
		Status:              req.Status,
	}
	if err = l.svcCtx.Model.AiModels.InsertV2(l.ctx, nil, data); err != nil {
		return nil, err
	}

	// 返回: 联表读出所属模型组 code/name
	resp = &types.ModelCreateResponse{}
	resp.Id = int64(data.Id)
	resp.ProviderId = int64(provider.Id)
	resp.ProviderCode = provider.Code
	resp.ProviderName = provider.Name
	resp.Code = data.Code
	resp.Name = data.Name
	resp.ModelName = data.ModelName
	resp.ApiProtocol = data.ApiProtocol
	resp.ContextWindow = data.ContextWindow
	resp.MaxOutputTokens = data.MaxOutputTokens
	resp.SupportFunctionCall = data.SupportFunctionCall
	resp.SupportThinking = data.SupportThinking
	resp.SupportVision = data.SupportVision
	resp.SupportPrefixCache = data.SupportPrefixCache
	resp.ServerTools = []string{}
	_ = sonic.UnmarshalString(data.ServerTools, &resp.ServerTools)
	resp.Temperature = data.Temperature
	resp.TopP = data.TopP
	resp.ModelOptions = data.ModelOptions
	resp.Status = data.Status
	resp.CreateTime = time.Now().Format(time.DateTime)
	resp.UpdateTime = resp.CreateTime
	return
}
