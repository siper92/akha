package metrics

import (
	"context"
	"time"

	"github.com/siper92/akha/projects/flow_gen/internal/service/ai"
)

const (
	FileName = "metrics.jsonl"

	DurationMs       = "duration_ms"
	AIDurationMs     = "ai_duration_ms"
	InputTokens      = "input_tokens"
	OutputTokens     = "output_tokens"
	CacheReadTokens  = "cache_read_tokens"
	CacheWriteTokens = "cache_write_tokens"
	ToolCalls        = "tool_calls"
)

type Scope struct {
	StepID   string
	ParentID string
	TaskID   int64
}

type Service interface {
	AI(scope Scope, resp ai.Response)
	Task(ctx context.Context, scope Scope, resp ai.Response, duration time.Duration) error
	Step(ctx context.Context, stepID string, duration time.Duration) error
	Flow(ctx context.Context, duration time.Duration) error
}
