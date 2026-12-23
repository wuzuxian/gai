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

type UpdateProvider struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewUpdateProvider(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *UpdateProvider {
	return &UpdateProvider{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *UpdateProvider) UpdateProvider(req *types.ProviderUpdateRequest) (resp *types.ProviderUpdateResponse, err error) {
	// 权限校验: JWT 鉴权 + 管理员角色校验
	isAdmin, err := l.svcCtx.Permission.IsAdmin(l.ctx)
	if err != nil {
		return nil, err
	}
	if !isAdmin {
		return nil, status.ErrorMessage(errcodes.AiForbiddenCode, "仅管理员可访问后台管理接口")
	}

	// 存在性校验
	record, err := l.svcCtx.Model.AiProviders.FindOne(l.ctx, nil, uint64(req.Id))
	if err != nil {
		if errors.Is(err, ai_providers.ErrNotFound) {
			return nil, status.ErrorMessage(errcodes.AiNotFoundCode, "模型组不存在")
		}
		return nil, err
	}

	// 参数校验
	if req.Name == "" {
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "name 不能为空")
	}
	if req.TimeoutSec != nil && *req.TimeoutSec <= 0 {
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "timeoutSec 必须大于 0")
	}
	if req.Status != nil && *req.Status != 0 && *req.Status != 1 {
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "status 仅允许 0(禁用)/1(启用)")
	}

	// 全量更新: code 与 driver 不可修改; apiKey 为空串或含 **** 掩码时保留原密钥;
	// 可选字段未传 (null) 时保留数据库原值; JSON 对象字段传空串保持不变, 传合法 JSON 字符串则整体覆盖
	record.Name = req.Name
	if req.BaseUrl != nil {
		record.BaseUrl = *req.BaseUrl
	}
	if req.ApiKey != "" && !l.svcCtx.Crypto.IsMasked(req.ApiKey) {
		record.ApiKey = l.svcCtx.Crypto.Encrypt(req.ApiKey)
	}
	if req.ExtraAuth != "" {
		var extraAuthMap map[string]any
		if err = sonic.UnmarshalString(req.ExtraAuth, &extraAuthMap); err != nil {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "extraAuth 必须是合法的 JSON 对象字符串")
		}
		if record.ExtraAuth, err = sonic.MarshalString(extraAuthMap); err != nil {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "extraAuth 序列化失败")
		}
	}
	if req.TimeoutSec != nil {
		record.TimeoutSec = *req.TimeoutSec
	}
	if req.CustomHeaders != "" {
		var customHeadersMap map[string]any
		if err = sonic.UnmarshalString(req.CustomHeaders, &customHeadersMap); err != nil {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "customHeaders 必须是合法的 JSON 对象字符串")
		}
		if record.CustomHeaders, err = sonic.MarshalString(customHeadersMap); err != nil {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "customHeaders 序列化失败")
		}
	}
	if req.ProviderOptions != "" {
		var providerOptionsMap map[string]any
		if err = sonic.UnmarshalString(req.ProviderOptions, &providerOptionsMap); err != nil {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "providerOptions 必须是合法的 JSON 对象字符串")
		}
		if record.ProviderOptions, err = sonic.MarshalString(providerOptionsMap); err != nil {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "providerOptions 序列化失败")
		}
	}
	if req.Status != nil {
		record.Status = *req.Status
	}
	// 显式刷新版本时间戳 (运行时实例缓存按 update_time 判定重建)
	record.UpdateTime = time.Now()
	if err = l.svcCtx.Model.AiProviders.Update(l.ctx, nil, record); err != nil {
		return nil, err
	}

	// 缓存失效: 该模型组下所有已缓存模型实例立即重建
	l.svcCtx.ModelManager.InvalidateProviderCache(uint64(req.Id))

	resp = &types.ProviderUpdateResponse{}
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
