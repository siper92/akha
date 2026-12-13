package site_test

import (
	"testing"

	"github.com/siper92/akha/projects/flow_gen/internal/flow/site"
)

func TestPlanStep(t *testing.T) {
	env := newStepEnv(t)
	env.runUntil(t, site.NewClarifyStep())
	before := env.ai.calls()

	res := env.run(t, site.NewPlanStep())

	if res.Outcome == "" {
		t.Fatal("plan step returned an empty outcome")
	}
	if got := env.ai.calls() - before; got != 1 {
		t.Fatalf("ai calls: got %d, want 1", got)
	}
}
