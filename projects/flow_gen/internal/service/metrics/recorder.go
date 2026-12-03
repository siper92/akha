package metrics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/siper92/akha/projects/flow_gen/internal/service/ai"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
)

var _ Service = (*Recorder)(nil)

type Recorder struct {
	mu      sync.Mutex
	runID   int64
	store   db.Store
	files   vfs.FSService
	content string
	totals  map[string]ai.Response
}

type record struct {
	Time     time.Time `json:"time"`
	RunID    int64     `json:"flow_run_id"`
	StepID   string    `json:"step_id,omitempty"`
	ParentID string    `json:"parent_id,omitempty"`
	TaskID   int64     `json:"task_id,omitempty"`
	Name     string    `json:"metric_name"`
	Value    float64   `json:"metric_value"`
}

func NewRecorder(ctx context.Context, runID int64, store db.Store, files vfs.FSService) (*Recorder, error) {
	content, err := files.ReadFile(ctx, FileName)
	if err != nil && !errors.Is(err, vfs.ErrNotFound) {
		return nil, fmt.Errorf("metrics: read: %w", err)
	}

	return &Recorder{
		runID:   runID,
		store:   store,
		files:   files,
		content: content,
		totals:  map[string]ai.Response{},
	}, nil
}

func (r *Recorder) AI(scope Scope, resp ai.Response) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.add("", resp)
	r.add(scope.StepID, resp)
	if scope.ParentID != "" {
		r.add(scope.ParentID, resp)
	}
}

func (r *Recorder) Task(ctx context.Context, scope Scope, resp ai.Response, duration time.Duration) error {
	r.AI(scope, resp)
	return r.save(ctx, scope, resp, duration)
}

func (r *Recorder) Step(ctx context.Context, stepID string, duration time.Duration) error {
	return r.save(ctx, Scope{StepID: stepID}, r.total(stepID), duration)
}

func (r *Recorder) Flow(ctx context.Context, duration time.Duration) error {
	return r.save(ctx, Scope{}, r.total(""), duration)
}

func (r *Recorder) add(key string, resp ai.Response) {
	total := r.totals[key]
	total.ToolCalls += resp.ToolCalls
	total.Duration += resp.Duration
	total.Usage.InputTokens += resp.Usage.InputTokens
	total.Usage.OutputTokens += resp.Usage.OutputTokens
	total.Usage.CacheReadTokens += resp.Usage.CacheReadTokens
	total.Usage.CacheWriteTokens += resp.Usage.CacheWriteTokens
	r.totals[key] = total
}

func (r *Recorder) total(key string) ai.Response {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.totals[key]
}

func (r *Recorder) save(ctx context.Context, scope Scope, resp ai.Response, duration time.Duration) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	values := []struct {
		name  string
		value float64
	}{
		{DurationMs, float64(duration.Milliseconds())},
		{AIDurationMs, float64(resp.Duration.Milliseconds())},
		{InputTokens, float64(resp.Usage.InputTokens)},
		{OutputTokens, float64(resp.Usage.OutputTokens)},
		{CacheReadTokens, float64(resp.Usage.CacheReadTokens)},
		{CacheWriteTokens, float64(resp.Usage.CacheWriteTokens)},
		{ToolCalls, float64(resp.ToolCalls)},
	}

	now := time.Now()
	for _, v := range values {
		if err := r.store.AddMetric(ctx, db.Metric{
			RunID:  r.runID,
			StepID: scope.StepID,
			TaskID: scope.TaskID,
			Name:   v.name,
			Value:  v.value,
		}); err != nil {
			return err
		}
		line, err := json.Marshal(record{
			Time:     now,
			RunID:    r.runID,
			StepID:   scope.StepID,
			ParentID: scope.ParentID,
			TaskID:   scope.TaskID,
			Name:     v.name,
			Value:    v.value,
		})
		if err != nil {
			return fmt.Errorf("metrics: encode: %w", err)
		}
		r.content += string(line) + "\n"
	}

	if err := r.files.WriteFile(ctx, FileName, r.content); err != nil {
		return fmt.Errorf("metrics: write: %w", err)
	}
	return nil
}
