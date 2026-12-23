package ai

import (
	"context"
	"net/http"
	"time"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/jzero-io/jzero/core/status"
	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jzero-io/jzero-admin/server/internal/errcodes"
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_models"
	"github.com/jzero-io/jzero-admin/server/internal/modelmanager"
	"github.com/jzero-io/jzero-admin/server/internal/svc"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
)

type TestModel struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewTestModel(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *TestModel {
	return &TestModel{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *TestModel) TestModel(req *types.ModelTestRequest) (resp *types.ModelTestResponse, err error) {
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

	// 实例化 (不绕过缓存): 驱动组合非法、配置缺失等在工厂 Build 阶段直接报错
	am, loaded, err := l.svcCtx.ModelManager.GetProbeModel(l.ctx, mdl.ProviderId, mdl.Id)
	if err != nil {
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "模型实例化失败: "+err.Error())
	}

	resp = &types.ModelTestResponse{
		Model: types.ModelTestSnapshot{
			ProviderCode:      loaded.ProviderCode,
			ProviderName:      loaded.ProviderName,
			Driver:            loaded.Driver,
			ApiProtocol:       loaded.ApiProtocol,
			UpstreamModelName: loaded.UpstreamModelName,
		},
	}

	// 探针请求: 固定 MaxTokens=1 的最小请求验证凭证/连通性/参数 (不经过配额装饰器, 不落库不扣减)
	startAt := time.Now()
	probeResp, probeErr := am.Generate(l.ctx, []*schema.AgenticMessage{schema.UserAgenticMessage("ping")}, model.WithMaxTokens(1))
	resp.LatencyMs = time.Since(startAt).Milliseconds()
	if probeErr != nil {
		resp.Success = false
		resp.ErrorMessage = probeErr.Error()
		return resp, nil
	}

	// 结果提取: 上游 Request ID 与完成原因
	meta := modelmanager.ExtractUnifiedMeta(probeResp)
	resp.Success = true
	resp.RequestID = meta.RequestID
	resp.FinishReason = meta.FinishReason
	return
}
