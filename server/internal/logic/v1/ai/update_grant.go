package ai

import (
	"context"
	"net/http"
	"time"

	"github.com/jzero-io/jzero/core/status"
	"github.com/jzero-io/jzero/core/stores/condition"
	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jzero-io/jzero-admin/server/internal/errcodes"
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_model_grants"
	"github.com/jzero-io/jzero-admin/server/internal/svc"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
	"github.com/jzero-io/jzero-admin/server/internal/utils"
)

type UpdateGrant struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewUpdateGrant(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *UpdateGrant {
	return &UpdateGrant{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *UpdateGrant) UpdateGrant(req *types.GrantUpdateRequest) (resp *types.GrantUpdateResponse, err error) {
	// 权限校验: JWT 鉴权 + 管理员角色校验
	isAdmin, err := l.svcCtx.Permission.IsAdmin(l.ctx)
	if err != nil {
		return nil, err
	}
	if !isAdmin {
		return nil, status.ErrorMessage(errcodes.AiForbiddenCode, "仅管理员可访问后台管理接口")
	}

	// 存在性校验 (授权主体与客体不可变更, 如需变更请删除重建)
	record, err := l.svcCtx.Model.AiModelGrants.FindOneByUuid(l.ctx, nil, req.Uuid)
	if err != nil {
		if errors.Is(err, ai_model_grants.ErrNotFound) {
			return nil, status.ErrorMessage(errcodes.AiNotFoundCode, "授权记录不存在")
		}
		return nil, err
	}

	// 局部更新: 仅更新传入字段, 避免全量更新将未传字段清零
	fields := map[string]any{}
	if req.QuotaMillionTokens != nil {
		quotaTokens, convertErr := utils.MillionToTokens(*req.QuotaMillionTokens)
		if convertErr != nil {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "quotaMillionTokens 非法: "+convertErr.Error())
		}
		fields["quota_tokens"] = quotaTokens
	}
	if req.ResetPolicy != "" {
		if req.ResetPolicy != "never" && req.ResetPolicy != "monthly" && req.ResetPolicy != "daily" {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "resetPolicy 仅支持 never/monthly/daily")
		}
		fields["reset_policy"] = req.ResetPolicy
	}
	// expire_time: 传空串表示清除 (NULL, 永久有效); 未传 (null) 保持不变; 合法时间串则更新
	if req.ExpireTime != nil {
		if *req.ExpireTime == "" {
			fields["expire_time"] = nil
		} else {
			parsed, parseErr := time.ParseInLocation(time.DateTime, *req.ExpireTime, time.Local)
			if parseErr != nil {
				return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "expireTime 格式非法, 应为 yyyy-MM-dd HH:mm:ss")
			}
			fields["expire_time"] = parsed
		}
	}
	if req.Status != "" {
		if req.Status != "1" && req.Status != "0" {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "status 仅支持 1(启用)/0(禁用)")
		}
		fields["status"] = req.Status
	}
	if len(fields) > 0 {
		if err = l.svcCtx.Model.AiModelGrants.UpdateFieldsByCondition(l.ctx, nil, fields,
			condition.NewChain().Equal(ai_model_grants.Uuid, req.Uuid).Build()...); err != nil {
			return nil, err
		}
	}

	// 返回: 重查记录联表返回
	record, err = l.svcCtx.Model.AiModelGrants.FindOneByUuid(l.ctx, nil, req.Uuid)
	if err != nil {
		return nil, err
	}

	// 联表主体名称
	var subjectName string
	switch record.SubjectType {
	case "role":
		roleRecord, roleErr := l.svcCtx.Model.ManageRole.FindOneByUuid(l.ctx, nil, record.SubjectUuid)
		if roleErr == nil {
			subjectName = roleRecord.Name
		}
	case "user":
		userRecord, userErr := l.svcCtx.Model.ManageUser.FindOneByUuid(l.ctx, nil, record.SubjectUuid)
		if userErr == nil {
			subjectName = userRecord.Nickname
		}
	}

	// 联表客体名称/标识
	var targetName, targetCode string
	switch record.TargetType {
	case "model":
		modelRecord, modelErr := l.svcCtx.Model.AiModels.FindOne(l.ctx, nil, record.TargetId)
		if modelErr == nil {
			targetName = modelRecord.Name
			targetCode = modelRecord.Code
		}
	case "provider":
		providerRecord, providerErr := l.svcCtx.Model.AiProviders.FindOne(l.ctx, nil, record.TargetId)
		if providerErr == nil {
			targetName = providerRecord.Name
			targetCode = providerRecord.Code
		}
	}

	// lastResetTime/expireTime 空串表示 null
	resp = &types.GrantUpdateResponse{}
	resp.Uuid = record.Uuid
	resp.SubjectType = record.SubjectType
	resp.SubjectName = subjectName
	resp.TargetType = record.TargetType
	resp.TargetName = targetName
	resp.TargetCode = targetCode
	resp.QuotaMillionTokens = utils.TokensToMillion(record.QuotaTokens)
	resp.UsedMillionTokens = utils.TokensToMillion(record.UsedTokens)
	resp.ResetPolicy = record.ResetPolicy
	if record.LastResetTime.Valid {
		resp.LastResetTime = record.LastResetTime.Time.Format(time.DateTime)
	}
	if record.ExpireTime.Valid {
		resp.ExpireTime = record.ExpireTime.Time.Format(time.DateTime)
	}
	resp.Status = record.Status
	resp.CreatedBy = record.CreatedBy
	resp.CreateTime = record.CreateTime.Format(time.DateTime)
	resp.UpdateTime = record.UpdateTime.Format(time.DateTime)
	return
}
