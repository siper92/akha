package ai_test

import (
	"context"
	"errors"
	"testing"

	"github.com/siper92/akha/projects/flow_gen/internal/service/ai"
)

type recSpy struct {
	records []ai.CallRecord
}

func (r *recSpy) RecordCall(rec ai.CallRecord) error {
	r.records = append(r.records, rec)

	return nil
}

func TestCallScopeRoundTrip(t *testing.T) {
	ctx := context.Background()
	if got := ai.CallScopeFrom(ctx); got != (ai.CallScope{}) {
		t.Fatalf("scope of empty context = %+v", got)
	}

	scoped := ai.WithCallScope(ctx, ai.CallScope{StepID: "implement", TaskID: 4})
	if got := ai.CallScopeFrom(scoped); got.StepID != "implement" || got.TaskID != 4 {
		t.Fatalf("scope = %+v", got)
	}
}

func TestRecordingClientForwards(t *testing.T) {
	spy := &recSpy{}
	inner := ai.NewMockText("mocked")
	client := ai.NewRecordingClient(inner, spy)

	ctx := ai.WithCallScope(context.Background(), ai.CallScope{StepID: "plan", TaskID: 2})
	req := ai.Request{System: "sys", Prompt: "do it", Model: ai.LevelSonnet}

	resp, err := client.Run(ctx, req)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if resp.Text != "mocked" {
		t.Fatalf("response = %+v", resp)
	}

	reqs := inner.Requests()
	if len(reqs) != 1 || reqs[0].Prompt != "do it" || reqs[0].System != "sys" || reqs[0].Model != ai.LevelSonnet {
		t.Fatalf("inner requests = %+v", reqs)
	}

	if len(spy.records) != 1 {
		t.Fatalf("records = %d, want 1", len(spy.records))
	}

	rec := spy.records[0]
	if rec.Scope.StepID != "plan" || rec.Scope.TaskID != 2 {
		t.Fatalf("recorded scope = %+v", rec.Scope)
	}
	if rec.Request.Prompt != "do it" || rec.Request.System != "sys" {
		t.Fatalf("recorded request = %+v", rec.Request)
	}
	if rec.Response.Text != "mocked" || rec.Err != nil {
		t.Fatalf("recorded response = %+v, err %v", rec.Response, rec.Err)
	}
}

func TestRecordingClientRecordsInnerError(t *testing.T) {
	innerErr := errors.New("api down")
	spy := &recSpy{}
	inner := ai.NewMock(func(req ai.Request) (ai.Response, error) {
		return ai.Response{Text: "partial"}, innerErr
	})

	_, err := ai.NewRecordingClient(inner, spy).Run(context.Background(), ai.Request{Prompt: "p"})
	if !errors.Is(err, innerErr) {
		t.Fatalf("Run err = %v, want inner error", err)
	}

	if len(spy.records) != 1 || !errors.Is(spy.records[0].Err, innerErr) || spy.records[0].Response.Text != "partial" {
		t.Fatalf("records = %+v", spy.records)
	}
	if spy.records[0].Scope != (ai.CallScope{}) {
		t.Fatalf("unscoped call scope = %+v", spy.records[0].Scope)
	}
}

func TestLevelConstants(t *testing.T) {
	levels := []ai.AIModelLevel{ai.LevelHaiku, ai.LevelSonnet, ai.LevelOpus}
	seen := map[ai.AIModelLevel]bool{}
	for _, l := range levels {
		if l == "" || seen[l] {
			t.Fatalf("levels not distinct and non-empty: %v", levels)
		}
		seen[l] = true
	}
}
