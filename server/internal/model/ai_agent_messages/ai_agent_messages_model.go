package ai_agent_messages

import (
	"github.com/eddieowens/opts"
	"github.com/jzero-io/jzero/core/stores/modelx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ AiAgentMessagesModel = (*customAiAgentMessagesModel)(nil)

type (
	// AiAgentMessagesModel is an interface to be customized, add more methods here,
	// and implement the added methods in customAiAgentMessagesModel.
	AiAgentMessagesModel interface {
		aiAgentMessagesModel
	}

	customAiAgentMessagesModel struct {
		*defaultAiAgentMessagesModel
	}
)

// NewAiAgentMessagesModel returns a model for the database table.
func NewAiAgentMessagesModel(conn sqlx.SqlConn, op ...opts.Opt[modelx.ModelOpts]) AiAgentMessagesModel {
	return &customAiAgentMessagesModel{
		defaultAiAgentMessagesModel: newAiAgentMessagesModel(conn, op...),
	}
}
