package ai

import (
	"context"
	"time"

	"github.com/jzero-io/jzero/core/status"
	"github.com/jzero-io/jzero/core/stores/condition"
	"github.com/pkg/errors"

	"github.com/jzero-io/jzero-admin/server/internal/agentmanager"
	"github.com/jzero-io/jzero-admin/server/internal/errcodes"
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_agent_sessions"
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_agents"
	"github.com/jzero-io/jzero-admin/server/internal/model/ai_models"
	"github.com/jzero-io/jzero-admin/server/internal/modelmanager"
	"github.com/jzero-io/jzero-admin/server/internal/svc"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
)

// fillAgentRecord Agent 数据行 -> 响应记录 (模型信息由 modelNames 填充, nil 表示无模型名缓存)
func fillAgentRecord(record *types.AiAgentRecord, agent *ai_agents.AiAgents, modelNames map[string]string) {
	record.Uuid = agent.Uuid
	record.Name = agent.Name
	record.Description = agent.Description
	record.SystemPrompt = agent.SystemPrompt
	record.Icon = agent.Icon
	record.DefaultModelCode = agent.DefaultModelCode
	record.Status = agent.Status
	record.CreateTime = agent.CreateTime.Format(time.DateTime)
	record.UpdateTime = agent.UpdateTime.Format(time.DateTime)
	if agent.DefaultModelCode == "" {
		return
	}
	if name, ok := modelNames[agent.DefaultModelCode]; ok {
		record.DefaultModelName = name
		record.DefaultModelValid = 1
	}
}

// fillSessionRecord 会话数据行 -> 响应记录
func fillSessionRecord(record *types.AiSessionRecord, session *ai_agent_sessions.AiAgentSessions) {
	record.Uuid = session.Uuid
	record.AgentUuid = session.AgentUuid
	record.Title = session.Title
	record.ModelCode = session.ModelCode
	record.Status = session.Status
	record.CreateTime = session.CreateTime.Format(time.DateTime)
	record.UpdateTime = session.UpdateTime.Format(time.DateTime)
}

// agentModelNames 批量查询模型 code -> name 映射
func agentModelNames(ctx context.Context, svcCtx *svc.ServiceContext, codes []string) map[string]string {
	result := make(map[string]string, len(codes))
	if len(codes) == 0 {
		return result
	}
	models, err := svcCtx.Model.AiModels.FindByCondition(ctx, nil,
		condition.NewChain().In(ai_models.Code, codes).Build()...)
	if err != nil {
		return result
	}
	for _, mdl := range models {
		result[mdl.Code] = mdl.Name
	}
	return result
}

// agentSessionCounts 批量统计各 Agent 下会话数量 (供列表删除提示)
func agentSessionCounts(ctx context.Context, svcCtx *svc.ServiceContext, agentUUIDs []string) map[string]int64 {
	counts, err := svcCtx.AgentManager.CountSessionsByAgentUUIDs(ctx, agentUUIDs)
	if err != nil {
		return map[string]int64{}
	}
	return counts
}

// checkAgentModelAvailable 校验模型对当前用户可用 (存在且启用且有有效授权, 供 Agent 默认模型/会话创建使用)
func checkAgentModelAvailable(ctx context.Context, svcCtx *svc.ServiceContext, userUUID string, roleUUIDs []string, modelCode string) error {
	models, err := svcCtx.ModelManager.GetAvailableModels(ctx, userUUID, roleUUIDs)
	if err != nil {
		return status.ErrorMessage(errcodes.AiInternalErrorCode, "查询可用模型失败")
	}
	for _, available := range models {
		if available.ModelCode == modelCode {
			return nil
		}
	}
	return status.ErrorMessage(errcodes.AiBadRequestCode, "模型 ["+modelCode+"] 不可用，请重新选择")
}

// mapAgentError agentmanager/modelmanager 运行时错误 -> 统一错误响应.
// 同时覆盖对话同步阶段错误 (含授权/配额), 各 logic 复用同一映射
func mapAgentError(err error, wrapMsg string) error {
	var quotaErr *modelmanager.QuotaExceededError
	switch {
	case errors.Is(err, agentmanager.ErrAgentNotFound):
		return status.ErrorMessage(errcodes.AiNotFoundCode, "智能体不存在")
	case errors.Is(err, agentmanager.ErrSessionNotFound):
		return status.ErrorMessage(errcodes.AiNotFoundCode, "会话不存在")
	case errors.Is(err, agentmanager.ErrSessionReadOnly):
		return status.ErrorMessage(errcodes.AiConflictCode, "智能体已删除，会话只读")
	case errors.Is(err, agentmanager.ErrGenerating):
		return status.ErrorMessage(errcodes.AiConflictCode, "上一条回复仍在生成中，请稍后再试")
	case errors.Is(err, agentmanager.ErrNoModel):
		return status.ErrorMessage(errcodes.AiBadRequestCode, "会话未绑定可用模型，请先选择模型")
	case errors.Is(err, agentmanager.ErrInvalidModel):
		return status.ErrorMessage(errcodes.AiBadRequestCode, "模型不可用，请重新选择模型")
	case errors.Is(err, modelmanager.ErrNoGrant):
		return status.ErrorMessage(errcodes.AiForbiddenCode, "无可用模型授权，请重新选择模型")
	case errors.As(err, &quotaErr):
		return status.ErrorMessage(errcodes.AiQuotaExceededCode, "模型 Token 配额已用尽")
	default:
		return status.ErrorMessage(errcodes.AiInternalErrorCode, wrapMsg)
	}
}
