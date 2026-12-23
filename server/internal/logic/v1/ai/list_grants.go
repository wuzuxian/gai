package ai

import (
	"context"
	"net/http"
	"time"

	"github.com/jzero-io/jzero/core/status"
	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jzero-io/jzero-admin/server/internal/errcodes"
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_model_grants"
	"github.com/jzero-io/jzero-admin/server/internal/svc"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
	"github.com/jzero-io/jzero-admin/server/internal/utils"
)

type ListGrants struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewListGrants(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *ListGrants {
	return &ListGrants{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *ListGrants) ListGrants(req *types.GrantListRequest) (resp *types.GrantListResponse, err error) {
	// 权限校验: JWT 鉴权 + 管理员角色校验
	isAdmin, err := l.svcCtx.Permission.IsAdmin(l.ctx)
	if err != nil {
		return nil, err
	}
	if !isAdmin {
		return nil, status.ErrorMessage(errcodes.AiForbiddenCode, "仅管理员可访问后台管理接口")
	}

	// 联表分页查询: subject_name 联查 manage_user/manage_role, target_name/target_code 联查 ai_models/ai_providers
	grants, total, err := l.svcCtx.Model.AiModelGrants.PageGrantDetails(l.ctx, nil, &ai_model_grants.PageGrantsParams{
		SubjectType: req.SubjectType,
		SubjectUUID: req.SubjectUuid,
		TargetType:  req.TargetType,
		TargetId:    uint64(req.TargetId),
		Status:      req.Status,
		Page:        req.Current,
		PageSize:    req.Size,
	})
	if err != nil {
		return nil, err
	}

	// lastResetTime/expireTime 空串表示 null
	records := make([]types.GrantRecord, 0, len(grants))
	for _, grant := range grants {
		record := types.GrantRecord{}
		record.Uuid = grant.Uuid
		record.SubjectType = grant.SubjectType
		record.SubjectName = grant.SubjectName
		record.TargetType = grant.TargetType
		record.TargetName = grant.TargetName
		record.TargetCode = grant.TargetCode
		// 额度换算: quota_tokens/used_tokens 经 TokensToMillion 转为百万 Token 单位
		record.QuotaMillionTokens = utils.TokensToMillion(grant.QuotaTokens)
		record.UsedMillionTokens = utils.TokensToMillion(grant.UsedTokens)
		record.ResetPolicy = grant.ResetPolicy
		if grant.LastResetTime.Valid {
			record.LastResetTime = grant.LastResetTime.Time.Format(time.DateTime)
		}
		if grant.ExpireTime.Valid {
			record.ExpireTime = grant.ExpireTime.Time.Format(time.DateTime)
		}
		record.Status = grant.Status
		record.CreatedBy = grant.CreatedBy
		record.CreateTime = grant.CreateTime.Format(time.DateTime)
		record.UpdateTime = grant.UpdateTime.Format(time.DateTime)
		records = append(records, record)
	}

	resp = &types.GrantListResponse{
		Records: records,
		PageResponse: types.PageResponse{
			Current: req.Current,
			Size:    req.Size,
			Total:   total,
		},
	}
	return
}
