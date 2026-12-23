package ai_model_usage_logs

import (
	"context"

	"github.com/eddieowens/opts"
	"github.com/huandu/go-sqlbuilder"
	"github.com/jzero-io/jzero/core/stores/condition"
	"github.com/jzero-io/jzero/core/stores/modelx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ AiModelUsageLogsModel = (*customAiModelUsageLogsModel)(nil)

type (
	// AiModelUsageLogsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customAiModelUsageLogsModel.
	AiModelUsageLogsModel interface {
		aiModelUsageLogsModel
		// SumTokensByCondition 按条件聚合 Token 消耗统计 (调用次数/输入输出/缓存/推理/总Token数)
		SumTokensByCondition(ctx context.Context, session sqlx.Session, conditions ...condition.Condition) (*UsageTokenStats, error)
	}

	customAiModelUsageLogsModel struct {
		*defaultAiModelUsageLogsModel
	}

	// UsageTokenStats Token 消耗统计结果
	UsageTokenStats struct {
		CallCount        int64 `db:"call_count"`        // 调用总次数
		PromptTokens     int64 `db:"prompt_tokens"`     // 输入Token总数
		CompletionTokens int64 `db:"completion_tokens"` // 输出Token总数
		CachedTokens     int64 `db:"cached_tokens"`     // 缓存命中Token总数
		ReasoningTokens  int64 `db:"reasoning_tokens"`  // 深度思考推理Token总数
		TotalTokens      int64 `db:"total_tokens"`      // 总计Token数
	}
)

// NewAiModelUsageLogsModel returns a model for the database table.
func NewAiModelUsageLogsModel(conn sqlx.SqlConn, op ...opts.Opt[modelx.ModelOpts]) AiModelUsageLogsModel {
	return &customAiModelUsageLogsModel{
		defaultAiModelUsageLogsModel: newAiModelUsageLogsModel(conn, op...),
	}
}

func (m *customAiModelUsageLogsModel) SumTokensByCondition(ctx context.Context, session sqlx.Session, conditions ...condition.Condition) (*UsageTokenStats, error) {
	sb := sqlbuilder.Select(
		"count(*) AS call_count",
		"COALESCE(sum(prompt_tokens), 0) AS prompt_tokens",
		"COALESCE(sum(completion_tokens), 0) AS completion_tokens",
		"COALESCE(sum(cached_tokens), 0) AS cached_tokens",
		"COALESCE(sum(reasoning_tokens), 0) AS reasoning_tokens",
		"COALESCE(sum(total_tokens), 0) AS total_tokens",
	).From(m.table)

	statement, args := condition.BuildSelectWithFlavor(m.flavor, sb, conditions...)

	var resp UsageTokenStats
	var err error
	if session != nil {
		err = session.QueryRowCtx(ctx, &resp, statement, args...)
	} else {
		err = m.conn.QueryRowCtx(ctx, &resp, statement, args...)
	}
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
