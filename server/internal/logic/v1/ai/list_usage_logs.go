package ai

import (
	"context"
	"net/http"
	"time"

	"github.com/jzero-io/jzero/core/stores/condition"
	"github.com/jzero-io/jzero/core/status"
	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jzero-io/jzero-admin/server/internal/errcodes"
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_model_usage_logs"
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_models"
	"github.com/jzero-io/jzero-admin/server/internal/svc"
	"github.com/jzero-io/jzero-admin/server/internal/utils"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
)

type ListUsageLogs struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewListUsageLogs(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *ListUsageLogs {
	return &ListUsageLogs{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *ListUsageLogs) ListUsageLogs(req *types.UsageLogsRequest) (resp *types.UsageLogsResponse, err error) {
	// 鉴权: 强制附加 user_uuid = 当前用户 条件 (数据隔离, 不可查询他人记录)
	authInfo, err := l.svcCtx.Permission.Current(l.ctx)
	if err != nil {
		return nil, err
	}

	// 时间范围参数校验 (含)
	var startTime, endTime time.Time
	if req.StartTime != "" {
		startTime, err = time.ParseInLocation(time.DateTime, req.StartTime, time.Local)
		if err != nil {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "startTime 格式非法, 应为 yyyy-MM-dd HH:mm:ss")
		}
	}
	if req.EndTime != "" {
		endTime, err = time.ParseInLocation(time.DateTime, req.EndTime, time.Local)
		if err != nil {
			return nil, status.ErrorMessage(errcodes.AiBadRequestCode, "endTime 格式非法, 应为 yyyy-MM-dd HH:mm:ss")
		}
	}

	// 条件构建: Equal / 时间范围 GreaterEqualThan + LessEqualThan, 空参数 WithSkip 跳过
	chain := condition.NewChain().
		Equal(ai_model_usage_logs.UserUuid, authInfo.Uuid).
		Equal(ai_model_usage_logs.ModelCode, req.ModelCode, condition.WithSkip(req.ModelCode == "")).
		Equal(ai_model_usage_logs.AgentCode, req.AgentCode, condition.WithSkip(req.AgentCode == "")).
		Equal(ai_model_usage_logs.Status, req.Status, condition.WithSkip(req.Status == ""))
	if req.IsStream != nil {
		chain = chain.Equal(ai_model_usage_logs.IsStream, *req.IsStream)
	}
	if req.StartTime != "" {
		chain = chain.GreaterEqualThan(ai_model_usage_logs.CreateTime, startTime)
	}
	if req.EndTime != "" {
		chain = chain.LessEqualThan(ai_model_usage_logs.CreateTime, endTime)
	}

	// 分页流水: create_time 倒序
	logs, total, err := l.svcCtx.Model.AiModelUsageLogs.PageByCondition(l.ctx, nil, chain.
		Page(req.Current, req.Size).
		OrderByDesc(ai_model_usage_logs.CreateTime).
		Build()...)
	if err != nil {
		return nil, err
	}

	// 聚合统计: 相同过滤条件 (不含分页/排序), 经 TokensToMillion 换算为百万 Token
	stats, err := l.svcCtx.Model.AiModelUsageLogs.SumTokensByCondition(l.ctx, nil, chain.Build()...)
	if err != nil {
		return nil, err
	}

	// 批量联查 ai_models 补充 modelName
	modelNameMap := map[uint64]string{}
	if len(logs) > 0 {
		var modelIds []any
		for _, item := range logs {
			modelIds = append(modelIds, item.ModelId)
		}
		models, mErr := l.svcCtx.Model.AiModels.FindByCondition(l.ctx, nil,
			condition.NewChain().In(ai_models.Id, modelIds).Build()...)
		if mErr != nil {
			return nil, mErr
		}
		for _, mdl := range models {
			modelNameMap[mdl.Id] = mdl.Name
		}
	}

	records := make([]types.UsageLogRecord, 0, len(logs))
	for _, item := range logs {
		record := types.UsageLogRecord{}
		record.RequestUuid = item.RequestUuid
		record.UpstreamRequestId = item.UpstreamRequestId
		record.ModelCode = item.ModelCode
		record.ModelName = modelNameMap[item.ModelId]
		record.AgentCode = item.AgentCode
		record.SessionId = item.SessionId
		record.IsStream = item.IsStream
		record.PromptTokens = item.PromptTokens
		record.CompletionTokens = item.CompletionTokens
		record.CachedTokens = item.CachedTokens
		record.ReasoningTokens = item.ReasoningTokens
		record.TotalTokens = item.TotalTokens
		record.LatencyMs = item.LatencyMs
		record.Status = item.Status
		record.ErrorMsg = item.ErrorMsg
		record.CreateTime = item.CreateTime.Format(time.DateTime)
		records = append(records, record)
	}

	resp = &types.UsageLogsResponse{
		Records: records,
		Stats: types.UsageStats{
			CallCount:               stats.CallCount,
			PromptMillionTokens:     utils.TokensToMillion(stats.PromptTokens),
			CompletionMillionTokens: utils.TokensToMillion(stats.CompletionTokens),
			CachedMillionTokens:     utils.TokensToMillion(stats.CachedTokens),
			ReasoningMillionTokens:  utils.TokensToMillion(stats.ReasoningTokens),
			TotalMillionTokens:      utils.TokensToMillion(stats.TotalTokens),
		},
		PageResponse: types.PageResponse{
			Current: req.Current,
			Size:    req.Size,
			Total:   total,
		},
	}
	return
}
