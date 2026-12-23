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
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_providers"
	"github.com/jzero-io/jzero-admin/server/internal/svc"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
)

type CreateProvider struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewCreateProvider(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *CreateProvider {
	return &CreateProvider{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *CreateProvider) CreateProvider(req *types.ProviderCreateRequest) (resp *types.ProviderCreateResponse, err error) {
	// 权限校验: JWT 鉴权 + 管理员角色校验
	isAdmin, err := l.svcCtx.Permission.IsAdmin(l.ctx)
	if err != nil {
		return nil, err
	}
	if !isAdmin {
		return nil, status.ErrorMessage(errcodes.AiForbiddenCode, "仅管理员可访问后台管理接口")
	}

	// 参数校验: code/name/driver 非空; driver 必须在枚举内; timeoutSec > 0
	if req.Code == "" || req.Name == "" || req.Driver == "" {
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "code、name、driver 不能为空")
	}
	switch req.Driver {
	case "ark", "claude", "deepseek", "gemini", "openai", "qwen":
	default:
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "driver 仅支持 ark/claude/deepseek/gemini/openai/qwen")
	}
	if req.TimeoutSec <= 0 {
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "timeoutSec 必须大于 0")
	}

	// 唯一性校验: code 全局唯一
	_, err = l.svcCtx.Model.AiProviders.FindOneByCode(l.ctx, nil, req.Code)
	if err == nil {
		return nil, status.ErrorMessage(errcodes.AiConflictCode, "模型组 code ["+req.Code+"] 已存在")
	} else if !errors.Is(err, ai_providers.ErrNotFound) {
		return nil, err
	}

	// JSON 对象字段: 请求传 JSON 字符串, 校验为合法 JSON 对象并规范化后入库 (extraAuth/customHeaders/providerOptions -> json 列)
	extraAuth := "{}"
	if req.ExtraAuth != "" {
		var extraAuthMap map[string]any
		if err = sonic.UnmarshalString(req.ExtraAuth, &extraAuthMap); err != nil {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "extraAuth 必须是合法的 JSON 对象字符串")
		}
		extraAuth, err = sonic.MarshalString(extraAuthMap)
		if err != nil {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "extraAuth 序列化失败")
		}
	}
	customHeaders := "{}"
	if req.CustomHeaders != "" {
		var customHeadersMap map[string]any
		if err = sonic.UnmarshalString(req.CustomHeaders, &customHeadersMap); err != nil {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "customHeaders 必须是合法的 JSON 对象字符串")
		}
		customHeaders, err = sonic.MarshalString(customHeadersMap)
		if err != nil {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "customHeaders 序列化失败")
		}
	}
	providerOptions := "{}"
	if req.ProviderOptions != "" {
		var providerOptionsMap map[string]any
		if err = sonic.UnmarshalString(req.ProviderOptions, &providerOptionsMap); err != nil {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "providerOptions 必须是合法的 JSON 对象字符串")
		}
		providerOptions, err = sonic.MarshalString(providerOptionsMap)
		if err != nil {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "providerOptions 序列化失败")
		}
	}

	// 敏感信息加密入库
	data := &ai_providers.AiProviders{
		Code:            req.Code,
		Name:            req.Name,
		Driver:          req.Driver,
		BaseUrl:         req.BaseUrl,
		ApiKey:          l.svcCtx.Crypto.Encrypt(req.ApiKey),
		ExtraAuth:       extraAuth,
		TimeoutSec:      req.TimeoutSec,
		CustomHeaders:   customHeaders,
		ProviderOptions: providerOptions,
		Status:          req.Status,
	}
	if err = l.svcCtx.Model.AiProviders.InsertV2(l.ctx, nil, data); err != nil {
		return nil, err
	}

	// 读回记录, apiKey 脱敏返回
	record, err := l.svcCtx.Model.AiProviders.FindOne(l.ctx, nil, data.Id)
	if err != nil {
		return nil, err
	}

	resp = &types.ProviderCreateResponse{}
	resp.Id = int64(record.Id)
	resp.Code = record.Code
	resp.Name = record.Name
	resp.Driver = record.Driver
	resp.BaseUrl = record.BaseUrl
	resp.ApiKey = l.svcCtx.Crypto.Mask(l.svcCtx.Crypto.Decrypt(record.ApiKey))
	resp.ExtraAuth = record.ExtraAuth
	resp.TimeoutSec = record.TimeoutSec
	resp.CustomHeaders = record.CustomHeaders
	resp.ProviderOptions = record.ProviderOptions
	resp.Status = record.Status
	resp.CreateTime = record.CreateTime.Format(time.DateTime)
	resp.UpdateTime = record.UpdateTime.Format(time.DateTime)
	return
}
