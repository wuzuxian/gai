package ai_agent_sessions

import (
	"errors"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var ErrNotFound = sqlx.ErrNotFound

// ErrGenerating 上一条回复仍在生成中 (并发拒绝乐观锁未命中)
var ErrGenerating = errors.New("session is generating")
