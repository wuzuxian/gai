package ai_providers

import (
	"github.com/eddieowens/opts"
	"github.com/jzero-io/jzero/core/stores/modelx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ AiProvidersModel = (*customAiProvidersModel)(nil)

type (
	// AiProvidersModel is an interface to be customized, add more methods here,
	// and implement the added methods in customAiProvidersModel.
	AiProvidersModel interface {
		aiProvidersModel
	}

	customAiProvidersModel struct {
		*defaultAiProvidersModel
	}
)

// NewAiProvidersModel returns a model for the database table.
func NewAiProvidersModel(conn sqlx.SqlConn, op ...opts.Opt[modelx.ModelOpts]) AiProvidersModel {
	return &customAiProvidersModel{
		defaultAiProvidersModel: newAiProvidersModel(conn, op...),
	}
}
