package site_test

import (
	"testing"

	"github.com/siper92/akha/projects/flow_gen/internal/flow/site"
)

func TestTasksStep(t *testing.T) {
	env := newStepEnv(t)
	env.runUntil(t, site.NewClarifyStep(), site.NewPlanStep())

	res := env.run(t, site.NewTaskStep())
	if res.Outcome == "" {
		t.Fatal("tasks step returned an empty outcome")
	}

	if got := env.store.storyCount(); got != 1 {
		t.Fatalf("stories: got %d, want 1", got)
	}
	if got := env.store.taskCount(); got != 2 {
		t.Fatalf("tasks: got %d, want 2", got)
	}
}
