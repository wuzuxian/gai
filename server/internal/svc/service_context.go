package svc

import (
	"net/http"

	"github.com/jzero-io/jzero-admin/core-engine/svc"
	"github.com/jzero-io/jzero/core/configcenter"
	"github.com/jzero-io/jzero/core/stores/modelx"
	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jzero-io/jzero-admin/server/internal/agentmanager"
	"github.com/jzero-io/jzero-admin/server/internal/config"
	"github.com/jzero-io/jzero-admin/server/internal/model"
	"github.com/jzero-io/jzero-admin/server/internal/modelmanager"
	"github.com/jzero-io/jzero-admin/server/internal/utils"
)

type ServiceContext struct {
	*svc.ServiceContext
	ConfigCenter configcenter.ConfigCenter[config.Config]
	Model        model.Model
	// Crypto 凭证加解密工具 (依赖配置 AESKey, 需要注入)
	Crypto *utils.Crypto
	// Permission 用户权限工具 (依赖数据库模型, 需要注入)
	Permission *utils.Permission
	// ModelManager 动态模型管理器 (依赖数据库模型与配置, 需要注入)
	ModelManager *modelmanager.ModelManager
	// AgentManager 用户智能体组合管理器 (依赖 ModelManager, 需要注入)
	AgentManager *agentmanager.AgentManager
	Middleware
}

func NewServiceContext(cc configcenter.ConfigCenter[config.Config], route2code func(r *http.Request) string) *ServiceContext {
	svcCtx := &ServiceContext{
		ConfigCenter: cc,
	}
	svcCtx.SetConfigListener()

	svcCtx.ServiceContext = svc.NewServiceContext(svcCtx.ConfigCenter.MustGetConfig().Config, route2code)
	svcCtx.Model = model.NewModel(svcCtx.SqlxConn, modelx.WithCachedConn(modelx.NewConnWithCache(svcCtx.SqlxConn, svcCtx.Cache)))

	svcCtx.Permission = utils.NewPermission(svcCtx.Model.ManageRole, utils.DefaultAdminRoleCodes)

	mmConfig := svcCtx.ConfigCenter.MustGetConfig().ModelManager
	crypto, err := utils.NewCrypto(mmConfig.AESKey)
	logx.Must(err)
	svcCtx.Crypto = crypto

	svcCtx.ModelManager = modelmanager.NewModelManager(
		svcCtx.Model,
		svcCtx.Crypto,
		modelmanager.BuildModelConfig{
			DefaultTimeoutSec: mmConfig.DefaultTimeoutSec,
			DefaultMaxTokens:  mmConfig.DefaultMaxTokens,
		},
	)

	svcCtx.AgentManager = agentmanager.NewAgentManager(svcCtx.Model, svcCtx.ModelManager)

	svcCtx.Middleware = NewMiddleware(svcCtx)
	return svcCtx
}
