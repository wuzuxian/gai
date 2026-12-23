package ai

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jzero-io/jzero/core/stores/condition"
	"github.com/jzero-io/jzero/core/status"
	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jzero-io/jzero-admin/server/internal/errcodes"
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_model_grants"
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_models"
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_providers"
	"github.com/jzero-io/jzero-admin/server/internal/model/manage_role"
	"github.com/jzero-io/jzero-admin/server/internal/model/manage_user"
	"github.com/jzero-io/jzero-admin/server/internal/svc"
	"github.com/jzero-io/jzero-admin/server/internal/utils"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
)

type CreateGrant struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewCreateGrant(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *CreateGrant {
	return &CreateGrant{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *CreateGrant) CreateGrant(req *types.GrantCreateRequest) (resp *types.GrantCreateResponse, err error) {
	// 权限校验: JWT 鉴权 + 管理员角色校验
	isAdmin, err := l.svcCtx.Permission.IsAdmin(l.ctx)
	if err != nil {
		return nil, err
	}
	if !isAdmin {
		return nil, status.ErrorMessage(errcodes.AiForbiddenCode, "仅管理员可访问后台管理接口")
	}

	// 当前登录管理员 (created_by 取其 uuid)
	authInfo, err := l.svcCtx.Permission.Current(l.ctx)
	if err != nil {
		return nil, err
	}

	// 参数校验
	if req.SubjectType != "role" && req.SubjectType != "user" {
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "subjectType 仅支持 role/user")
	}
	if req.TargetType != "provider" && req.TargetType != "model" {
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "targetType 仅支持 provider/model")
	}
	if req.TargetId <= 0 {
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "targetId 不能为空")
	}
	// 额度换算: NaN/Inf 报 400; -1 不限制; >0 乘以 1,000,000 存精确值
	quotaTokens, err := utils.MillionToTokens(req.QuotaMillionTokens)
	if err != nil {
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "quotaMillionTokens 非法: "+err.Error())
	}
	if req.ResetPolicy == "" {
		req.ResetPolicy = "never"
	}
	if req.ResetPolicy != "never" && req.ResetPolicy != "monthly" && req.ResetPolicy != "daily" {
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "resetPolicy 仅支持 never/monthly/daily")
	}
	if req.Status == "" {
		req.Status = "1"
	}
	if req.Status != "1" && req.Status != "0" {
		return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "status 仅支持 1(启用)/0(禁用)")
	}
	var expireTime sql.NullTime
	if req.ExpireTime != "" {
		parsed, parseErr := time.ParseInLocation(time.DateTime, req.ExpireTime, time.Local)
		if parseErr != nil {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "expireTime 格式非法, 应为 yyyy-MM-dd HH:mm:ss")
		}
		expireTime = sql.NullTime{Time: parsed, Valid: true}
	}

	// 主体存在性校验 (并取主体展示名称)
	var subjectName string
	switch req.SubjectType {
	case "role":
		roleRecord, roleErr := l.svcCtx.Model.ManageRole.FindOneByUuid(l.ctx, nil, req.SubjectUuid)
		if roleErr != nil {
			if errors.Is(roleErr, manage_role.ErrNotFound) {
				return nil, status.ErrorMessage(errcodes.AiNotFoundCode, "角色不存在")
			}
			return nil, roleErr
		}
		subjectName = roleRecord.Name
	case "user":
		userRecord, userErr := l.svcCtx.Model.ManageUser.FindOneByUuid(l.ctx, nil, req.SubjectUuid)
		if userErr != nil {
			if errors.Is(userErr, manage_user.ErrNotFound) {
				return nil, status.ErrorMessage(errcodes.AiNotFoundCode, "用户不存在")
			}
			return nil, userErr
		}
		subjectName = userRecord.Nickname
	}

	// 客体存在性校验 (并取客体展示名称/标识)
	var targetName, targetCode string
	switch req.TargetType {
	case "model":
		modelRecord, modelErr := l.svcCtx.Model.AiModels.FindOne(l.ctx, nil, uint64(req.TargetId))
		if modelErr != nil {
			if errors.Is(modelErr, ai_models.ErrNotFound) {
				return nil, status.ErrorMessage(errcodes.AiNotFoundCode, "模型不存在")
			}
			return nil, modelErr
		}
		targetName = modelRecord.Name
		targetCode = modelRecord.Code
	case "provider":
		providerRecord, providerErr := l.svcCtx.Model.AiProviders.FindOne(l.ctx, nil, uint64(req.TargetId))
		if providerErr != nil {
			if errors.Is(providerErr, ai_providers.ErrNotFound) {
				return nil, status.ErrorMessage(errcodes.AiNotFoundCode, "模型组不存在")
			}
			return nil, providerErr
		}
		targetName = providerRecord.Name
		targetCode = providerRecord.Code
	}

	// 唯一性校验: 同一主体对同一客体仅允许一条授权 (数据库另有 uk_subject_target 唯一键兜底)
	_, err = l.svcCtx.Model.AiModelGrants.FindOneByCondition(l.ctx, nil, condition.NewChain().
		Equal(ai_model_grants.SubjectType, req.SubjectType).
		Equal(ai_model_grants.SubjectUuid, req.SubjectUuid).
		Equal(ai_model_grants.TargetType, req.TargetType).
		Equal(ai_model_grants.TargetId, req.TargetId).
		Build()...)
	if err == nil {
		return nil, status.ErrorMessage(errcodes.AiConflictCode, "该主体对指定客体的授权已存在")
	} else if !errors.Is(err, ai_model_grants.ErrNotFound) {
		return nil, err
	}

	// 额度换算落库: uuid 服务端生成, used_tokens 初始为 0, created_by 取当前登录管理员
	data := &ai_model_grants.AiModelGrants{
		Uuid:        uuid.New().String(),
		SubjectType: req.SubjectType,
		SubjectUuid: req.SubjectUuid,
		TargetType:  req.TargetType,
		TargetId:    uint64(req.TargetId),
		QuotaTokens: quotaTokens,
		UsedTokens:  0,
		ResetPolicy: req.ResetPolicy,
		ExpireTime:  expireTime,
		Status:      req.Status,
		CreatedBy:   authInfo.Uuid,
	}
	if err = l.svcCtx.Model.AiModelGrants.InsertV2(l.ctx, nil, data); err != nil {
		return nil, err
	}

	// 读回记录 (取数据库落库时间戳)
	record, err := l.svcCtx.Model.AiModelGrants.FindOneByUuid(l.ctx, nil, data.Uuid)
	if err != nil {
		return nil, err
	}

	// 返回: 联表名称 + 百万 Token 换算 (lastResetTime/expireTime 空串表示 null)
	resp = &types.GrantCreateResponse{}
	resp.Uuid = record.Uuid
	resp.SubjectType = record.SubjectType
	resp.SubjectName = subjectName
	resp.TargetType = record.TargetType
	resp.TargetName = targetName
	resp.TargetCode = targetCode
	resp.QuotaMillionTokens = utils.TokensToMillion(record.QuotaTokens)
	resp.UsedMillionTokens = utils.TokensToMillion(record.UsedTokens)
	resp.ResetPolicy = record.ResetPolicy
	if record.ExpireTime.Valid {
		resp.ExpireTime = record.ExpireTime.Time.Format(time.DateTime)
	}
	resp.Status = record.Status
	resp.CreatedBy = record.CreatedBy
	resp.CreateTime = record.CreateTime.Format(time.DateTime)
	resp.UpdateTime = record.UpdateTime.Format(time.DateTime)
	return
}
