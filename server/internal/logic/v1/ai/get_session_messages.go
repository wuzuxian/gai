package ai

import (
	"context"
	"net/http"
	"time"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jzero-io/jzero-admin/server/internal/agentmanager"
	"github.com/jzero-io/jzero-admin/server/internal/svc"
	types "github.com/jzero-io/jzero-admin/server/internal/types/v1/ai"
)

type GetSessionMessages struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewGetSessionMessages(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *GetSessionMessages {
	return &GetSessionMessages{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *GetSessionMessages) GetSessionMessages(req *types.SessionMessagesRequest) (resp *types.SessionMessagesResponse, err error) {
	// 鉴权: JWT 解析当前用户
	authInfo, err := l.svcCtx.Permission.Current(l.ctx)
	if err != nil {
		return nil, err
	}

	// 加载会话全量消息 (归属校验在 agentmanager 内)
	records, err := l.svcCtx.AgentManager.GetSessionMessages(l.ctx, authInfo.Uuid, req.Uuid)
	if err != nil {
		return nil, mapAgentError(err, "查询会话消息失败")
	}

	// content_blocks 结构直接透传 (与附录 A 对齐)
	messages := make([]types.MessageRecord, 0, len(records))
	for _, record := range records {
		message := types.MessageRecord{
			Id:         int64(record.Id),
			Role:       record.Role,
			ModelCode:  record.ModelCode,
			CreateTime: record.CreateTime.Format(time.DateTime),
		}
		for _, block := range record.Content.ContentBlocks {
			message.Content = append(message.Content, convertContentBlock(block))
		}
		messages = append(messages, message)
	}

	resp = &types.SessionMessagesResponse{
		Records: messages,
	}
	return resp, nil
}

// convertContentBlock agentmanager 文本块 -> 响应结构: 按 block 类型填充对应文本字段
func convertContentBlock(block agentmanager.ContentBlock) types.ContentBlock {
	result := types.ContentBlock{Type: string(block.Type)}
	switch block.Type {
	case agentmanager.BlockUserInputText:
		if block.UserInputText != nil {
			result.UserInputText = &types.UserInputText{Text: block.UserInputText.Text}
		}
	case agentmanager.BlockAssistantGenText:
		if block.AssistantGenText != nil {
			result.AssistantGenText = &types.AssistantGenText{Text: block.AssistantGenText.Text}
		}
	}
	return result
}
