package agentmanager

import (
	"encoding/json"
	"fmt"

	"github.com/bytedance/sonic"
	"github.com/cloudwego/eino/schema"
)

// BlockType 消息块类型, 扩展 tools 时在此新增 (如 tool_call / tool_result), 不改表结构
type BlockType string

const (
	BlockUserInputText    BlockType = "user_input_text"
	BlockAssistantGenText BlockType = "assistant_gen_text"
)

// 角色 (与 schema.AgenticRoleType 对齐, 落库为冗余字段)
const (
	RoleUser      = "user"
	RoleAssistant = "assistant"
)

// UserInputText 用户文本输入块
type UserInputText struct {
	Text string `json:"text"`
}

// AssistantGenText 模型生成文本块
type AssistantGenText struct {
	Text string `json:"text"`
}

// ContentBlock 对应 eino-agent 文档中 JSONL 一行的 content_blocks 元素:
// {"type":"user_input_text","user_input_text":{"text":"..."}}
type ContentBlock struct {
	Type             BlockType         `json:"type"`
	UserInputText    *UserInputText    `json:"user_input_text,omitempty"`
	AssistantGenText *AssistantGenText `json:"assistant_gen_text,omitempty"`
}

// MessageContent 一条消息的完整 JSON (ai_agent_messages.content 列, JSONL 风格一行)
type MessageContent struct {
	Role          string         `json:"role"`
	ContentBlocks []ContentBlock `json:"content_blocks"`
}

// EncodeMessageContent 序列化落库, 并校验 role 与 block 类型一致性
func EncodeMessageContent(content *MessageContent) (string, error) {
	if content == nil || len(content.ContentBlocks) == 0 {
		return "", fmt.Errorf("message content is empty")
	}
	switch content.Role {
	case RoleUser:
		for _, block := range content.ContentBlocks {
			if block.Type != BlockUserInputText || block.UserInputText == nil {
				return "", fmt.Errorf("user message requires user_input_text blocks")
			}
		}
	case RoleAssistant:
		for _, block := range content.ContentBlocks {
			if block.Type != BlockAssistantGenText || block.AssistantGenText == nil {
				return "", fmt.Errorf("assistant message requires assistant_gen_text blocks")
			}
		}
	default:
		return "", fmt.Errorf("unsupported message role: %s", content.Role)
	}
	raw, err := sonic.Marshal(content)
	if err != nil {
		return "", fmt.Errorf("marshal message content: %w", err)
	}
	return string(raw), nil
}

// DecodeMessageContent 反序列化 (容错: json 库保证结构合法, 校验 role 与 block 一致性)
func DecodeMessageContent(raw string) (*MessageContent, error) {
	content := &MessageContent{}
	if err := sonic.Unmarshal([]byte(raw), content); err != nil {
		return nil, fmt.Errorf("unmarshal message content: %w", err)
	}
	if content.Role == "" || len(content.ContentBlocks) == 0 {
		return nil, fmt.Errorf("message content is empty or missing role")
	}
	return content, nil
}

// Text 便捷取首个文本块内容
func (m *MessageContent) Text() string {
	if m == nil {
		return ""
	}
	for _, block := range m.ContentBlocks {
		switch block.Type {
		case BlockUserInputText:
			if block.UserInputText != nil {
				return block.UserInputText.Text
			}
		case BlockAssistantGenText:
			if block.AssistantGenText != nil {
				return block.AssistantGenText.Text
			}
		}
	}
	return ""
}

// NewUserContent 构造 user 消息内容
func NewUserContent(text string) *MessageContent {
	return &MessageContent{
		Role: RoleUser,
		ContentBlocks: []ContentBlock{{
			Type:          BlockUserInputText,
			UserInputText: &UserInputText{Text: text},
		}},
	}
}

// NewAssistantContent 构造 assistant 消息内容
func NewAssistantContent(text string) *MessageContent {
	return &MessageContent{
		Role: RoleAssistant,
		ContentBlocks: []ContentBlock{{
			Type:             BlockAssistantGenText,
			AssistantGenText: &AssistantGenText{Text: text},
		}},
	}
}

// ToAgenticMessages 业务层消息 -> eino 模型输入 (对应文档 msgops.NormalizeMessagesForModelInput):
// content_blocks 与 schema.AgenticMessage 的 JSON 结构天然对齐, 直接 sonic 编解码转换
func ToAgenticMessages(records []*MessageRecord) ([]*schema.AgenticMessage, error) {
	msgs := make([]*schema.AgenticMessage, 0, len(records))
	for _, record := range records {
		raw, err := json.Marshal(record.Content)
		if err != nil {
			return nil, fmt.Errorf("re-marshal message content: %w", err)
		}
		msg := &schema.AgenticMessage{}
		if err := sonic.Unmarshal(raw, msg); err != nil {
			return nil, fmt.Errorf("unmarshal to agentic message: %w", err)
		}
		msgs = append(msgs, msg)
	}
	return msgs, nil
}

// UserAgenticText 构造本轮用户输入的模型消息
func UserAgenticText(text string) *schema.AgenticMessage {
	return schema.UserAgenticMessage(text)
}

// AssistantAgenticText 构造 assistant 模型消息 (追加历史用)
func AssistantAgenticText(text string) *schema.AgenticMessage {
	return &schema.AgenticMessage{
		Role: schema.AgenticRoleTypeAssistant,
		ContentBlocks: []*schema.ContentBlock{
			schema.NewContentBlock(&schema.AssistantGenText{Text: text}),
		},
	}
}
