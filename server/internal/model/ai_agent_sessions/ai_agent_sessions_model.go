package ai_agent_sessions

import (
	"context"

	"github.com/eddieowens/opts"
	"github.com/jzero-io/jzero/core/stores/modelx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ AiAgentSessionsModel = (*customAiAgentSessionsModel)(nil)

type (
	// AiAgentSessionsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customAiAgentSessionsModel.
	AiAgentSessionsModel interface {
		aiAgentSessionsModel
		// AcquireGenerating 并发拒绝乐观锁: generating 0->1, affected==0 表示上一条回复仍在生成中
		AcquireGenerating(ctx context.Context, sessionId uint64) error
	}

	customAiAgentSessionsModel struct {
		*defaultAiAgentSessionsModel
	}
)

// NewAiAgentSessionsModel returns a model for the database table.
func NewAiAgentSessionsModel(conn sqlx.SqlConn, op ...opts.Opt[modelx.ModelOpts]) AiAgentSessionsModel {
	return &customAiAgentSessionsModel{
		defaultAiAgentSessionsModel: newAiAgentSessionsModel(conn, op...),
	}
}

// AcquireGenerating 并发拒绝乐观锁: 仅当 generating=0 时置为 1, 未更新任何行说明已在生成中
func (m *customAiAgentSessionsModel) AcquireGenerating(ctx context.Context, sessionId uint64) error {
	result, err := m.conn.ExecCtx(ctx, "UPDATE ai_agent_sessions SET generating = 1 WHERE id = ? AND generating = 0", sessionId)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrGenerating
	}
	return nil
}
