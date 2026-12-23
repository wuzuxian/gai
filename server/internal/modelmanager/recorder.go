package modelmanager

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"

	grantsmodel "github.com/jzero-io/jzero-admin/server/internal/model/ai_model_grants"
	usagemodel "github.com/jzero-io/jzero-admin/server/internal/model/ai_model_usage_logs"
)

// UsageRecorder 用量记录器: 异步原子扣减配额 + 写审计流水 (需求文档 1.1 第6步)
type UsageRecorder interface {
	// AsyncRecord 异步记录调用结果 (扣减配额 + 落库), 不阻塞调用方
	AsyncRecord(entry *UsageLogRecord)
	// Close 等待队列中的记录处理完成
	Close()
}

type defaultUsageRecorder struct {
	grantsModel grantsmodel.AiModelGrantsModel
	usageModel  usagemodel.AiModelUsageLogsModel
	ch          chan *UsageLogRecord
	done        chan struct{}
	closeOnce   sync.Once
}

// NewUsageRecorder 创建并启动异步记录协程
func NewUsageRecorder(grantsModel grantsmodel.AiModelGrantsModel, usageModel usagemodel.AiModelUsageLogsModel, bufferSize int) UsageRecorder {
	if bufferSize <= 0 {
		bufferSize = 1024
	}
	r := &defaultUsageRecorder{
		grantsModel: grantsModel,
		usageModel:  usageModel,
		ch:          make(chan *UsageLogRecord, bufferSize),
		done:        make(chan struct{}),
	}
	go r.loop()
	return r
}

func (r *defaultUsageRecorder) AsyncRecord(entry *UsageLogRecord) {
	if entry == nil {
		return
	}
	if entry.RequestUUID == "" {
		entry.RequestUUID = uuid.NewString()
	}
	select {
	case r.ch <- entry:
	default:
		// 队列打满时丢弃并告警, 不阻塞业务调用
		logx.Errorf("modelmanager: usage record queue is full, drop request [%s]", entry.RequestUUID)
	}
}

func (r *defaultUsageRecorder) Close() {
	r.closeOnce.Do(func() {
		close(r.ch)
		<-r.done
	})
}

func (r *defaultUsageRecorder) loop() {
	defer close(r.done)
	ctx := context.Background()
	for entry := range r.ch {
		r.record(ctx, entry)
	}
}

func (r *defaultUsageRecorder) record(ctx context.Context, entry *UsageLogRecord) {
	start := time.Now()

	// 1. 并发安全原子扣减 (需求文档 5.2)
	if entry.GrantID > 0 && entry.TotalTokens > 0 && entry.Status != UsageStatusQuotaExceeded {
		ok, err := r.grantsModel.IncrUsedTokens(ctx, nil, entry.GrantID, int64(entry.TotalTokens))
		if err != nil {
			logx.Errorf("modelmanager: incr used tokens failed, grant [%d] request [%s]: %v", entry.GrantID, entry.RequestUUID, err)
		} else if !ok {
			logx.Errorf("modelmanager: grant [%d] quota exceeded during deduction, request [%s], tokens [%d]",
				entry.GrantID, entry.RequestUUID, entry.TotalTokens)
		}
	}

	// 2. 写调用审计流水
	data := &usagemodel.AiModelUsageLogs{
		RequestUuid:       entry.RequestUUID,
		UpstreamRequestId: entry.UpstreamRequestID,
		UserUuid:          entry.UserUUID,
		GrantId:           entry.GrantID,
		AgentCode:         entry.AgentCode,
		SessionId:         entry.SessionID,
		ProviderId:        entry.ProviderID,
		ModelId:           entry.ModelID,
		ModelCode:         entry.ModelCode,
		PromptTokens:      int64(entry.PromptTokens),
		CompletionTokens:  int64(entry.CompletionTokens),
		CachedTokens:      int64(entry.CachedTokens),
		ReasoningTokens:   int64(entry.ReasoningTokens),
		TotalTokens:       int64(entry.TotalTokens),
		LatencyMs:         int64(entry.LatencyMs),
		Status:            entry.Status,
		ErrorMsg:          entry.ErrorMsg,
	}
	if entry.IsStream {
		data.IsStream = 1
	}
	if err := r.usageModel.InsertV2(ctx, nil, data); err != nil {
		logx.Errorf("modelmanager: insert usage log failed, request [%s]: %v", entry.RequestUUID, err)
	}

	logx.Debugw("modelmanager: usage recorded",
		logx.Field("request", entry.RequestUUID),
		logx.Field("cost", time.Since(start).String()))
}
