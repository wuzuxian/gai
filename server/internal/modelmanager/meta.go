package modelmanager

import (
	"github.com/cloudwego/eino-ext/components/model/agenticark"
	"github.com/cloudwego/eino-ext/components/model/agenticdeepseek"
	"github.com/cloudwego/eino-ext/components/model/agenticopenai"
	"github.com/cloudwego/eino-ext/components/model/agenticqwen"
	"github.com/cloudwego/eino/schema"
)

// UnifiedMeta 各厂商 ResponseMeta 统一提取结果
type UnifiedMeta struct {
	RequestID    string
	FinishReason string
}

// ExtractUnifiedMeta 跨厂商 ResponseMeta 统一提取器 (需求文档 3.2),
// 部分厂商使用强类型扩展字段, 部分使用 Extension any, 统一封装供计费与日志模块调用.
func ExtractUnifiedMeta(msg *schema.AgenticMessage) UnifiedMeta {
	if msg == nil || msg.ResponseMeta == nil {
		return UnifiedMeta{}
	}
	rm := msg.ResponseMeta
	if rm.ClaudeExtension != nil {
		return UnifiedMeta{
			RequestID:    rm.ClaudeExtension.ID,
			FinishReason: rm.ClaudeExtension.StopReason,
		}
	}
	if rm.GeminiExtension != nil {
		return UnifiedMeta{
			RequestID:    rm.GeminiExtension.ID,
			FinishReason: rm.GeminiExtension.FinishReason,
		}
	}
	if rm.OpenAIExtension != nil {
		return UnifiedMeta{
			RequestID:    rm.OpenAIExtension.ID,
			FinishReason: string(rm.OpenAIExtension.Status),
		}
	}
	switch ext := rm.Extension.(type) {
	case *agenticark.ResponseMetaExtension:
		return UnifiedMeta{RequestID: ext.ID, FinishReason: string(ext.Status)}
	case *agenticopenai.ChatResponseMetaExtension:
		return UnifiedMeta{RequestID: ext.ID, FinishReason: ext.FinishReason}
	case *agenticdeepseek.ResponseMetaExtension:
		return UnifiedMeta{FinishReason: ext.FinishReason}
	case *agenticqwen.ResponseMetaExtension:
		return UnifiedMeta{FinishReason: ext.FinishReason}
	}
	return UnifiedMeta{}
}
