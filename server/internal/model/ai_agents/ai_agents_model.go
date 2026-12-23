package ai_agents

import (
	"github.com/eddieowens/opts"
	"github.com/jzero-io/jzero/core/stores/modelx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ AiAgentsModel = (*customAiAgentsModel)(nil)

type (
	// AiAgentsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customAiAgentsModel.
	AiAgentsModel interface {
		aiAgentsModel
	}

	customAiAgentsModel struct {
		*defaultAiAgentsModel
	}
)

// NewAiAgentsModel returns a model for the database table.
func NewAiAgentsModel(conn sqlx.SqlConn, op ...opts.Opt[modelx.ModelOpts]) AiAgentsModel {
	return &customAiAgentsModel{
		defaultAiAgentsModel: newAiAgentsModel(conn, op...),
	}
}
