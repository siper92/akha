package knowledge

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/siper92/akha/projects/flow_gen/internal/runctx"
	"github.com/siper92/akha/projects/flow_gen/internal/service/ai"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
)

const unscopedStep = "flow"

type RecorderParams struct {
	Root      vfs.FSService
	Repo      db.Repository
	Layout    runctx.Layout
	FlowRunID int64
}

type callRecorder struct {
	mu sync.Mutex
	p  RecorderParams
}

var _ ai.CallRecorder = (*callRecorder)(nil)

func NewCallRecorder(p RecorderParams) ai.CallRecorder {
	return &callRecorder{p: p}
}

func (r *callRecorder) RecordCall(rec ai.CallRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	step := rec.Scope.StepID
	if step == "" {
		step = unscopedStep
	}

	seq, err := r.nextSeq(step, rec.Scope.TaskID)
	if err != nil {
		return err
	}

	reqPath := r.p.Layout.CallFile(step, rec.Scope.TaskID, seq, "request")
	respPath := r.p.Layout.CallFile(step, rec.Scope.TaskID, seq, "response")
	if err := writeFile(r.p.Root, reqPath, requestText(rec.Request)); err != nil {
		return err
	}
	if err := writeFile(r.p.Root, respPath, responseText(rec)); err != nil {
		return err
	}

	if r.p.Repo == nil {
		return nil
	}

	row := db.CallRow{
		FlowRunID:        r.p.FlowRunID,
		StepID:           step,
		TaskID:           rec.Scope.TaskID,
		Seq:              int64(seq),
		Model:            rec.Response.Model,
		InputTokens:      rec.Response.Usage.InputTokens,
		OutputTokens:     rec.Response.Usage.OutputTokens,
		CacheReadTokens:  rec.Response.Usage.CacheReadTokens,
		CacheWriteTokens: rec.Response.Usage.CacheWriteTokens,
		ToolCalls:        int64(rec.Response.ToolCalls),
		Rounds:           int64(rec.Response.Rounds),
		DurationMs:       rec.Response.Duration.Milliseconds(),
		RequestPath:      reqPath,
		ResponsePath:     respPath,
	}
	if rec.Err != nil {
		row.Error = rec.Err.Error()
	}

	return r.p.Repo.RecordCall(context.Background(), row)
}

func (r *callRecorder) nextSeq(step string, taskID int64) (int, error) {
	for seq := 1; ; seq++ {
		exists, err := r.p.Root.Exists(r.p.Layout.CallFile(step, taskID, seq, "request"))
		if err != nil {
			return 0, fmt.Errorf("knowledge: check call file: %w", err)
		}

		if !exists {
			return seq, nil
		}
	}
}

func requestText(req ai.Request) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# request\n\nmodel level: %s\n", req.Model)
	if len(req.Tools) > 0 {
		names := make([]string, 0, len(req.Tools))
		for _, t := range req.Tools {
			names = append(names, t.Name())
		}
		fmt.Fprintf(&b, "tools: %s\n", strings.Join(names, ", "))
	}
	if req.System != "" {
		fmt.Fprintf(&b, "\n## system\n\n%s\n", req.System)
	}
	fmt.Fprintf(&b, "\n## prompt\n\n%s\n", req.Prompt)

	return b.String()
}

func responseText(rec ai.CallRecord) string {
	var b strings.Builder
	resp := rec.Response
	fmt.Fprintf(&b, "# response\n\nmodel: %s\nrounds: %d\ntool calls: %d\n", resp.Model, resp.Rounds, resp.ToolCalls)
	fmt.Fprintf(&b, "tokens in: %d out: %d\n", resp.Usage.InputTokens, resp.Usage.OutputTokens)
	if rec.Err != nil {
		fmt.Fprintf(&b, "\n## error\n\n%s\n", rec.Err.Error())
	}
	fmt.Fprintf(&b, "\n## text\n\n%s\n", resp.Text)

	return b.String()
}

func writeFile(root vfs.FSService, name string, content string) error {
	parts := strings.Split(name, "/")
	for i := 1; i < len(parts); i++ {
		dir := strings.Join(parts[:i], "/")
		exists, err := root.Exists(dir)
		if err != nil {
			return fmt.Errorf("knowledge: check dir %s: %w", dir, err)
		}

		if exists {
			continue
		}

		if err := root.CreateDir(dir); err != nil {
			return fmt.Errorf("knowledge: create dir %s: %w", dir, err)
		}
	}

	if err := root.WriteFile(name, content); err != nil {
		return fmt.Errorf("knowledge: write %s: %w", name, err)
	}

	return nil
}
