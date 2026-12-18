package runctx_test

import (
	"testing"

	"github.com/siper92/akha/projects/flow_gen/internal/runctx"
)

func TestLayoutConstants(t *testing.T) {
	cases := []struct {
		got  string
		want string
	}{
		{runctx.MetaFileName, ".versioned.yaml"},
		{runctx.DBFile, "gen.db"},
		{runctx.PromptsDir, "prompts"},
		{runctx.ExecDir, "exec"},
		{runctx.VersionsDir, ".versions"},
		{runctx.FlowInputFile, "exec/flow_input"},
		{runctx.MetricsFile, "metrics.jsonl"},
	}

	for _, tc := range cases {
		if tc.got != tc.want {
			t.Fatalf("constant = %q, want %q", tc.got, tc.want)
		}
	}

	if runctx.LayoutVersion != 1 {
		t.Fatalf("LayoutVersion = %d, want 1", runctx.LayoutVersion)
	}
}

func TestLayoutPaths(t *testing.T) {
	l := runctx.NewLayout("site_gen_x")
	if l.Flow != "site_gen_x" {
		t.Fatalf("NewLayout flow = %q", l.Flow)
	}

	cases := []struct {
		name string
		got  string
		want string
	}{
		{"step def clarify", l.StepDefPath(1, "clarify"), "prompts/1.clarify/clarify.md"},
		{"step def implement", l.StepDefPath(4, "implement"), "prompts/4.implement/implement.md"},
		{"flow input", l.FlowInput(), "exec/flow_input"},
		{"flow dir", l.FlowDir(), "exec/site_gen_x"},
		{"step input", l.StepInput("plan"), "exec/site_gen_x/plan_input.md"},
		{"step output md", l.StepOutput("plan", ".md"), "exec/site_gen_x/plan_output.md"},
		{"step output json", l.StepOutput("tasks", ".json"), "exec/site_gen_x/tasks_output.json"},
		{"task input", l.TaskFile(1, 2, "input"), "exec/site_gen_x/implement/story_1_task_2_input.md"},
		{"task output", l.TaskFile(3, 14, "output"), "exec/site_gen_x/implement/story_3_task_14_output.md"},
		{"call request", l.CallFile("implement", 7, 1, "request"), "exec/site_gen_x/calls/implement/t7_1_request.md"},
		{"call response", l.CallFile("clarify", 0, 2, "response"), "exec/site_gen_x/calls/clarify/t0_2_response.md"},
	}

	for _, tc := range cases {
		if tc.got != tc.want {
			t.Fatalf("%s = %q, want %q", tc.name, tc.got, tc.want)
		}
	}
}

func TestSnapshotPath(t *testing.T) {
	cases := []struct {
		path    string
		version int
		want    string
	}{
		{"prompts/2.plan/plan.md", 1, ".versions/prompts/2.plan/plan.md/v1.md"},
		{"prompts/2.plan/plan.md", 12, ".versions/prompts/2.plan/plan.md/v12.md"},
		{"exec/f/tasks_output.json", 2, ".versions/exec/f/tasks_output.json/v2.json"},
		{"exec/flow_input", 1, ".versions/exec/flow_input/v1"},
	}

	for _, tc := range cases {
		if got := runctx.SnapshotPath(tc.path, tc.version); got != tc.want {
			t.Fatalf("SnapshotPath(%q, %d) = %q, want %q", tc.path, tc.version, got, tc.want)
		}
	}
}

func TestParseStepDir(t *testing.T) {
	cases := []struct {
		dir   string
		order int
		step  string
		ok    bool
	}{
		{"1.clarify", 1, "clarify", true},
		{"2.plan", 2, "plan", true},
		{"10.implement", 10, "implement", true},
		{"clarify", 0, "", false},
		{"x.clarify", 0, "", false},
		{"1.", 0, "", false},
		{"", 0, "", false},
	}

	for _, tc := range cases {
		order, step, ok := runctx.ParseStepDir(tc.dir)
		if order != tc.order || step != tc.step || ok != tc.ok {
			t.Fatalf("ParseStepDir(%q) = %d, %q, %v; want %d, %q, %v", tc.dir, order, step, ok, tc.order, tc.step, tc.ok)
		}
	}
}

func TestStepDefPathParsesBack(t *testing.T) {
	l := runctx.NewLayout("f")
	p := l.StepDefPath(3, "tasks")
	dir := p[len(runctx.PromptsDir)+1 : len(p)-len("/tasks.md")]

	order, step, ok := runctx.ParseStepDir(dir)
	if !ok || order != 3 || step != "tasks" {
		t.Fatalf("ParseStepDir(%q) = %d, %q, %v", dir, order, step, ok)
	}
}
