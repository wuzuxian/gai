package modelmanager

import (
	"time"

	"github.com/jzero-io/jzero-admin/server/internal/model/ai_model_grants"
)

// 状态常量
const (
	// UsageStatusSuccess 调用成功
	UsageStatusSuccess = "success"
	// UsageStatusFailed 调用失败
	UsageStatusFailed = "failed"
	// UsageStatusQuotaExceeded 配额超限
	UsageStatusQuotaExceeded = "quota_exceeded"
)

// LoadedModel 运行时实例化输入: 提供商 + 模型组合快照 (api_key 为解密后的明文)
type LoadedModel struct {
	// 提供商信息
	ProviderID      uint64
	ProviderCode    string
	ProviderName    string
	Driver          string
	BaseURL         string
	APIKey          string
	ExtraAuth       map[string]any
	CustomHeaders   map[string]string
	ProviderOptions map[string]any
	TimeoutSec      int64

	// 模型信息
	UpstreamModelName string // 实际传递给上游API的模型名/EndpointID
	ModelID           uint64
	ModelCode         string
	ModelName         string
	ApiProtocol       string
	ContextWindow     int64
	MaxOutputTokens   int64
	Temperature       float64
	TopP              float64
	ServerTools       []string
	ModelOptions      map[string]any

	// 版本戳: 任一侧更新时间变化即触发运行时实例重建
	VersionAt time.Time
}

// ModelGrantRecord 本次调用命中的授权记录快照 (计费用)
type ModelGrantRecord struct {
	ID          uint64
	UUID        string
	SubjectType string
	TargetType  string
	QuotaTokens int64
	UsedTokens  int64
}

// UsageLogRecord 一次模型调用的审计流水
type UsageLogRecord struct {
	RequestUUID       string
	UpstreamRequestID string
	UserUUID          string
	GrantID           uint64
	AgentCode         string
	SessionID         string
	ProviderID        uint64
	ModelID           uint64
	ModelCode         string
	IsStream          bool
	PromptTokens      int
	CompletionTokens  int
	CachedTokens      int
	ReasoningTokens   int
	TotalTokens       int
	LatencyMs         int
	Status            string
	ErrorMsg          string
}

// AvailableModel 用户可用模型: 数据库查询结果 + 百万Token额度换算
type AvailableModel struct {
	ai_model_grants.AvailableModel
	QuotaMillionTokens     float64 // 配额(百万Token), -1 表示不限制
	UsedMillionTokens      float64 // 已用(百万Token)
	RemainingMillionTokens float64 // 剩余(百万Token), -1 表示不限制
}

// ModelOptions 运行时调用附加上下文
type ModelOptions struct {
	// AgentCode 所属Agent/工作流标识
	AgentCode string
	// SessionID 多轮对话会话ID
	SessionID string
}
