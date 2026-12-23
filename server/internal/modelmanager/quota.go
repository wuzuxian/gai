package modelmanager

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
)

// QuotaTrackedModel 流式/非流式无侵入计费装饰器 (需求文档 6.2):
// 调用前校验配额, 调用后提取 TokenUsage 异步扣减并写审计流水
type QuotaTrackedModel struct {
	inner     model.AgenticModel
	loaded    *LoadedModel
	grant     *ModelGrantRecord
	userUUID  string
	agentCode string
	sessionID string
	recorder  UsageRecorder
}

var _ model.AgenticModel = (*QuotaTrackedModel)(nil)

func (m *QuotaTrackedModel) Generate(ctx context.Context, input []*schema.AgenticMessage, opts ...model.Option) (*schema.AgenticMessage, error) {
	if err := m.checkQuota(); err != nil {
		return nil, err
	}

	start := time.Now()
	resp, err := m.inner.Generate(ctx, input, opts...)
	latency := int(time.Since(start).Milliseconds())

	m.recordResult(resp, err, latency, false)
	return resp, err
}

func (m *QuotaTrackedModel) Stream(ctx context.Context, input []*schema.AgenticMessage, opts ...model.Option) (*schema.StreamReader[*schema.AgenticMessage], error) {
	if err := m.checkQuota(); err != nil {
		return nil, err
	}

	start := time.Now()
	sr, err := m.inner.Stream(ctx, input, opts...)
	if err != nil {
		m.recordResult(nil, err, int(time.Since(start).Milliseconds()), true)
		return nil, err
	}

	outSR, outSW := schema.Pipe[*schema.AgenticMessage](10)
	go func() {
		defer outSW.Close()
		defer sr.Close()

		var chunks []*schema.AgenticMessage
		var streamErr error

		for {
			chunk, recvErr := sr.Recv()
			if recvErr != nil {
				if recvErr != io.EOF {
					streamErr = recvErr
				}
				break
			}
			chunks = append(chunks, chunk)
			if closed := outSW.Send(chunk, nil); closed {
				break
			}
		}

		var finalMsg *schema.AgenticMessage
		if len(chunks) > 0 {
			finalMsg, _ = schema.ConcatAgenticMessages(chunks)
		}
		m.recordResult(finalMsg, streamErr, int(time.Since(start).Milliseconds()), true)
	}()

	return outSR, nil
}

func (m *QuotaTrackedModel) checkQuota() error {
	if m.grant == nil {
		return nil
	}
	if m.grant.QuotaTokens == 0 {
		return fmt.Errorf("model [%s] access denied: quota is 0", m.loaded.ModelCode)
	}
	if m.grant.QuotaTokens > 0 && m.grant.UsedTokens >= m.grant.QuotaTokens {
		return &QuotaExceededError{
			ModelCode:  m.loaded.ModelCode,
			UsedTokens: m.grant.UsedTokens,
			Quota:      m.grant.QuotaTokens,
		}
	}
	return nil
}

// QuotaExceededError 配额超限错误, 调用方可通过 errors.As 识别并返回友好提示
type QuotaExceededError struct {
	ModelCode  string
	UsedTokens int64
	Quota      int64
}

func (e *QuotaExceededError) Error() string {
	return fmt.Sprintf("model [%s] token quota exceeded (used: %d / limit: %d)", e.ModelCode, e.UsedTokens, e.Quota)
}

func (m *QuotaTrackedModel) recordResult(msg *schema.AgenticMessage, callErr error, latencyMs int, isStream bool) {
	entry := &UsageLogRecord{
		RequestUUID: uuid.NewString(),
		UserUUID:    m.userUUID,
		AgentCode:   m.agentCode,
		SessionID:   m.sessionID,
		ProviderID:  m.loaded.ProviderID,
		ModelID:     m.loaded.ModelID,
		ModelCode:   m.loaded.ModelCode,
		IsStream:    isStream,
		LatencyMs:   latencyMs,
		Status:      UsageStatusSuccess,
	}
	if m.grant != nil {
		entry.GrantID = m.grant.ID
	}

	if callErr != nil {
		entry.Status = UsageStatusFailed
		entry.ErrorMsg = callErr.Error()
	}

	if msg != nil && msg.ResponseMeta != nil {
		meta := ExtractUnifiedMeta(msg)
		entry.UpstreamRequestID = meta.RequestID
		if usage := msg.ResponseMeta.TokenUsage; usage != nil {
			entry.PromptTokens = usage.PromptTokens
			entry.CompletionTokens = usage.CompletionTokens
			entry.TotalTokens = usage.TotalTokens
			entry.CachedTokens = usage.PromptTokenDetails.CachedTokens
			entry.ReasoningTokens = usage.CompletionTokensDetails.ReasoningTokens
		}
	}

	m.recorder.AsyncRecord(entry)
}
