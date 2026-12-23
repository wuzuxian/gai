package agentmanager

import (
	"context"
	"fmt"
	"strings"

	"github.com/jzero-io/jzero/core/stores/condition"

	sessionsmodel "github.com/jzero-io/jzero-admin/server/internal/model/ai_agent_sessions"
	agentsmodel "github.com/jzero-io/jzero-admin/server/internal/model/ai_agents"
)

// AgentListFilter Agent 列表过滤条件
type AgentListFilter struct {
	Name        string
	Description string
	Page        int64
	Size        int64
}

// CreateAgent 创建智能体 (uuid/user_uuid 由调用方生成传入; 默认模型有效性校验在 logic 层经由 ModelManager 完成)
func (m *AgentManager) CreateAgent(ctx context.Context, agent *agentsmodel.AiAgents) (*agentsmodel.AiAgents, error) {
	if strings.TrimSpace(agent.Name) == "" || strings.TrimSpace(agent.SystemPrompt) == "" {
		return nil, fmt.Errorf("name and systemPrompt are required")
	}
	if err := m.Model.AiAgents.InsertV2(ctx, nil, agent); err != nil {
		return nil, err
	}
	return m.Model.AiAgents.FindOneByUuid(ctx, nil, agent.Uuid)
}

// UpdateAgent 更新智能体 (归属校验: user_uuid 必须匹配, 否则 ErrAgentNotFound)
func (m *AgentManager) UpdateAgent(ctx context.Context, userUUID, agentUUID string, mutate func(agent *agentsmodel.AiAgents)) (*agentsmodel.AiAgents, error) {
	agent, err := m.FindAgent(ctx, userUUID, agentUUID)
	if err != nil {
		return nil, err
	}
	mutate(agent)
	if err := m.Model.AiAgents.Update(ctx, nil, agent); err != nil {
		return nil, err
	}
	return m.Model.AiAgents.FindOneByUuid(ctx, nil, agentUUID)
}

// FindAgent 按 uuid + 创建者查询未软删 Agent (跨用户访问他人 Agent 一律 NotFound)
func (m *AgentManager) FindAgent(ctx context.Context, userUUID, agentUUID string) (*agentsmodel.AiAgents, error) {
	agent, err := m.Model.AiAgents.FindOneByCondition(ctx, nil,
		condition.NewChain().
			Equal(agentsmodel.Uuid, agentUUID).
			Equal(agentsmodel.UserUuid, userUUID).
			IsNull(agentsmodel.DeletedAt).
			Build()...)
	if err != nil {
		return nil, ErrAgentNotFound
	}
	return agent, nil
}

// ListAgents 分页查询当前用户的 Agent 列表 (按 update_time 倒序)
func (m *AgentManager) ListAgents(ctx context.Context, userUUID string, filter AgentListFilter) ([]*agentsmodel.AiAgents, int64, error) {
	conds := condition.NewChain().
		Equal(agentsmodel.UserUuid, userUUID).
		IsNull(agentsmodel.DeletedAt).
		Like(agentsmodel.Name, "%"+filter.Name+"%", condition.WithSkip(strings.TrimSpace(filter.Name) == "")).
		Like(agentsmodel.Description, "%"+filter.Description+"%", condition.WithSkip(strings.TrimSpace(filter.Description) == "")).
		OrderByDesc(agentsmodel.UpdateTime).
		Build()

	list, total, err := m.Model.AiAgents.PageByCondition(ctx, nil, conds...)
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// DeleteAgent 软删 Agent 并将其下所有会话置为只读 (历史会话保留可查看, 禁止继续对话)
func (m *AgentManager) DeleteAgent(ctx context.Context, userUUID, agentUUID string) error {
	agent, err := m.FindAgent(ctx, userUUID, agentUUID)
	if err != nil {
		return err
	}
	if err := m.Model.AiAgents.DeleteByCondition(ctx, nil, condition.NewChain().Equal(agentsmodel.Id, agent.Id).Build()...); err != nil {
		return err
	}
	// 会话只读联动
	return m.Model.AiAgentSessions.UpdateFieldsByCondition(ctx, nil,
		map[string]any{"status": SessionStatusReadOnly},
		condition.NewChain().
			Equal(sessionsmodel.AgentUuid, agentUUID).
			Equal(sessionsmodel.UserUuid, userUUID).
			IsNull(sessionsmodel.DeletedAt).
			Build()...)
}

// CountSessionsByAgentUUIDs 批量统计各 Agent 下会话数量 (供列表删除提示)
func (m *AgentManager) CountSessionsByAgentUUIDs(ctx context.Context, agentUUIDs []string) (map[string]int64, error) {
	result := make(map[string]int64, len(agentUUIDs))
	if len(agentUUIDs) == 0 {
		return result, nil
	}
	rows, err := m.Model.AiAgentSessions.FindByCondition(ctx, nil,
		condition.NewChain().
			In(sessionsmodel.AgentUuid, agentUUIDs).
			IsNull(sessionsmodel.DeletedAt).
			Build()...)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.AgentUuid]++
	}
	return result, nil
}
