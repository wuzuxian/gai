package ai_models

import (
	"github.com/eddieowens/opts"
	"github.com/jzero-io/jzero/core/stores/modelx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ AiModelsModel = (*customAiModelsModel)(nil)

type (
	// AiModelsModel is an interface to be customized, add more methods here,
	// and implement the added methods in customAiModelsModel.
	AiModelsModel interface {
		aiModelsModel
	}

	customAiModelsModel struct {
		*defaultAiModelsModel
	}
)

// NewAiModelsModel returns a model for the database table.
func NewAiModelsModel(conn sqlx.SqlConn, op ...opts.Opt[modelx.ModelOpts]) AiModelsModel {
	return &customAiModelsModel{
		defaultAiModelsModel: newAiModelsModel(conn, op...),
	}
}
