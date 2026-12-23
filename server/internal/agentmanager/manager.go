package agentmanager

import (
	"github.com/jzero-io/jzero-admin/server/internal/model"
	"github.com/jzero-io/jzero-admin/server/internal/modelmanager"
)

// AgentManager 用户智能体组合管理器:
// 依赖 ModelManager 获取模型实例 (松耦合, 仅通过其公开接口), 提供智能体/会话/消息的业务层能力与对话编排
type AgentManager struct {
	// Model 数据库模型集合 (新增表操作时直接取用, 无需改构造函数)
	Model        model.Model
	modelManager *modelmanager.ModelManager
}

// NewAgentManager 创建智能体管理器
func NewAgentManager(mdl model.Model, modelManager *modelmanager.ModelManager) *AgentManager {
	return &AgentManager{
		Model:        mdl,
		modelManager: modelManager,
	}
}
