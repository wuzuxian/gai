package agentmanager

import (
	"context"
	"strings"
	"time"

	"github.com/jzero-io/jzero/core/stores/condition"

	sessionsmodel "github.com/jzero-io/jzero-admin/server/internal/model/ai_agent_sessions"
)

// SessionListFilter 会话列表过滤条件
type SessionListFilter struct {
	AgentUuid string
	Title     string
	Page      int64
	Size      int64
}

// CreateSession 显式创建会话 (title 初始化为默认值; 首条用户消息落库时自动生成)
func (m *AgentManager) CreateSession(ctx context.Context, session *sessionsmodel.AiAgentSessions) (*sessionsmodel.AiAgentSessions, error) {
	if session.Title == "" {
		session.Title = DefaultSessionTitle
	}
	if err := m.Model.AiAgentSessions.InsertV2(ctx, nil, session); err != nil {
		return nil, err
	}
	return m.Model.AiAgentSessions.FindOneByUuid(ctx, nil, session.Uuid)
}

// FindSession 按 uuid + 创建者查询未软删会话 (跨用户访问他人会话一律 NotFound)
func (m *AgentManager) FindSession(ctx context.Context, userUUID, sessionUUID string) (*sessionsmodel.AiAgentSessions, error) {
	session, err := m.Model.AiAgentSessions.FindOneByCondition(ctx, nil,
		condition.NewChain().
			Equal(sessionsmodel.Uuid, sessionUUID).
			Equal(sessionsmodel.UserUuid, userUUID).
			IsNull(sessionsmodel.DeletedAt).
			Build()...)
	if err != nil {
		return nil, ErrSessionNotFound
	}
	return session, nil
}

// ListSessions 分页查询某 Agent 下的会话列表 (按 update_time 倒序, 最近活跃在前)
func (m *AgentManager) ListSessions(ctx context.Context, userUUID string, filter SessionListFilter) ([]*sessionsmodel.AiAgentSessions, int64, error) {
	conds := condition.NewChain().
		Equal(sessionsmodel.UserUuid, userUUID).
		Equal(sessionsmodel.AgentUuid, filter.AgentUuid).
		IsNull(sessionsmodel.DeletedAt).
		Like(sessionsmodel.Title, "%"+filter.Title+"%", condition.WithSkip(strings.TrimSpace(filter.Title) == "")).
		OrderByDesc(sessionsmodel.UpdateTime).
		Build()

	list, total, err := m.Model.AiAgentSessions.PageByCondition(ctx, nil, conds...)
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// RenameSession 手动改名 (改名后自动标题逻辑不再覆盖: 仅 title 为默认值时才自动生成)
func (m *AgentManager) RenameSession(ctx context.Context, userUUID, sessionUUID, title string) (*sessionsmodel.AiAgentSessions, error) {
	if strings.TrimSpace(title) == "" {
		return nil, ErrSessionNotFound
	}
	session, err := m.FindSession(ctx, userUUID, sessionUUID)
	if err != nil {
		return nil, err
	}
	if err := m.Model.AiAgentSessions.UpdateFieldsByCondition(ctx, nil,
		map[string]any{"title": title},
		condition.NewChain().Equal(sessionsmodel.Id, session.Id).Build()...); err != nil {
		return nil, err
	}
	return m.Model.AiAgentSessions.FindOneByUuid(ctx, nil, sessionUUID)
}

// DeleteSession 软删会话 (消息记录保留, 随会话不可见)
func (m *AgentManager) DeleteSession(ctx context.Context, userUUID, sessionUUID string) error {
	session, err := m.FindSession(ctx, userUUID, sessionUUID)
	if err != nil {
		return err
	}
	return m.Model.AiAgentSessions.UpdateFieldsByCondition(ctx, nil,
		map[string]any{"deleted_at": time.Now()},
		condition.NewChain().Equal(sessionsmodel.Id, session.Id).Build()...)
}

// UpdateSessionModel 更新会话当前模型 (对话前调用, 实现「下一条消息起生效」语义)
func (m *AgentManager) UpdateSessionModel(ctx context.Context, sessionID uint64, modelCode string) error {
	return m.Model.AiAgentSessions.UpdateFieldsByCondition(ctx, nil,
		map[string]any{"model_code": modelCode},
		condition.NewChain().Equal(sessionsmodel.Id, sessionID).Build()...)
}

// AcquireGenerating 并发拒绝乐观锁: generating 0->1, affected==0 表示上一条回复仍在生成中
func (m *AgentManager) AcquireGenerating(ctx context.Context, sessionID uint64) error {
	return m.Model.AiAgentSessions.AcquireGenerating(ctx, sessionID)
}

// ReleaseGenerating 生成结束/出错/连接断开时复位并发开关 (defer 兜底)
func (m *AgentManager) ReleaseGenerating(ctx context.Context, sessionID uint64) {
	_ = m.Model.AiAgentSessions.UpdateFieldsByCondition(ctx, nil,
		map[string]any{"generating": 0},
		condition.NewChain().Equal(sessionsmodel.Id, sessionID).Build()...)
}

// TouchSession 刷新会话 update_time (新消息落库后调用, 列表按最近活跃排序)
func (m *AgentManager) TouchSession(ctx context.Context, sessionID uint64) error {
	return m.Model.AiAgentSessions.UpdateFieldsByCondition(ctx, nil,
		map[string]any{"update_time": time.Now()},
		condition.NewChain().Equal(sessionsmodel.Id, sessionID).Build()...)
}
