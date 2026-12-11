package site_test

import (
	"testing"

	"github.com/siper92/akha/projects/flow_gen/internal/flow/site"
)

func TestClarifyStep(t *testing.T) {
	env := newStepEnv(t)
	step := site.NewClarifyStep()
	if step.ID() == "" {
		t.Fatal("clarify step has an empty id")
	}

	res := env.run(t, step)

	if res.Outcome == "" {
		t.Fatal("clarify step returned an empty outcome")
	}
	if got := env.ai.calls(); got != 1 {
		t.Fatalf("ai calls: got %d, want 1", got)
	}
}
