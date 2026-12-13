package site_test

import (
	"testing"

	"github.com/siper92/akha/projects/flow_gen/internal/flow/site"
)

func TestImplementStep(t *testing.T) {
	env := newStepEnv(t)
	env.runUntil(t, site.NewClarifyStep(), site.NewPlanStep(), site.NewTaskStep())

	res := env.run(t, site.NewImplementStep())
	if res.Outcome == "" {
		t.Fatal("implement step returned an empty outcome")
	}

	done, failed := env.store.finishedCount()
	if failed != 0 {
		t.Fatalf("failed tasks: got %d, want 0", failed)
	}
	if done != 2 {
		t.Fatalf("done tasks: got %d, want 2", done)
	}
}
