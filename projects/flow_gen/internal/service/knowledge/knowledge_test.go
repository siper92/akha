package knowledge_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/siper92/akha/projects/flow_gen/internal/runctx"
	db_sdk "github.com/siper92/akha/projects/flow_gen/internal/sdk/db-sdk"
	"github.com/siper92/akha/projects/flow_gen/internal/service/ai"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/knowledge"
	"github.com/siper92/akha/projects/flow_gen/internal/service/version"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
	"github.com/siper92/akha/projects/flow_gen/internal/testkit"
)

type kwEnv struct {
	dir    string
	root   vfs.FSService
	repo   db.Repository
	vers   version.Service
	layout runctx.Layout
	svc    knowledge.Service
}

func kwSetup(t *testing.T) kwEnv {
	t.Helper()

	dir := testkit.RunContextDir(t)
	root, err := vfs.NewDisk(dir)
	if err != nil {
		t.Fatalf("NewDisk: %v", err)
	}

	repo := testkit.OpenRepo(t, dir)
	rc, err := repo.EnsureRunContext(context.Background(), testkit.CtxBasic, testkit.CtxBasicKind)
	if err != nil {
		t.Fatalf("EnsureRunContext: %v", err)
	}

	vers, err := version.New(version.Params{Root: root, Store: repo, RunContextID: rc.ID, Context: testkit.CtxBasic, Kind: testkit.CtxBasicKind})
	if err != nil {
		t.Fatalf("version.New: %v", err)
	}

	layout := runctx.NewLayout(testkit.CtxBasic)
	svc, err := knowledge.New(knowledge.Params{FlowID: testkit.CtxBasic, Root: root, Repo: repo, Versions: vers, Layout: layout})
	if err != nil {
		t.Fatalf("knowledge.New: %v", err)
	}

	return kwEnv{dir: dir, root: root, repo: repo, vers: vers, layout: layout, svc: svc}
}

func kwVersions(saved []version.Saved, path string) []int {
	out := []int{}
	for _, s := range saved {
		if s.Path == path {
			out = append(out, s.Version)
		}
	}

	return out
}

func TestFlowID(t *testing.T) {
	env := kwSetup(t)

	if env.svc.FlowID() != testkit.CtxBasic {
		t.Fatalf("FlowID = %q", env.svc.FlowID())
	}
}

func TestGetClarify(t *testing.T) {
	env := kwSetup(t)

	data, err := env.svc.Get("clarify")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}

	if data.StepID != "clarify" {
		t.Fatalf("StepID = %q", data.StepID)
	}
	if strings.TrimSpace(data.MD) != testkit.ClarifyDefContent {
		t.Fatalf("MD = %q", data.MD)
	}
	if !strings.Contains(data.Input, "# clarify input") {
		t.Fatalf("Input = %q", data.Input)
	}
	if !strings.Contains(data.Output, "# clarify output") {
		t.Fatalf("Output = %q", data.Output)
	}

	for _, p := range []string{testkit.ClarifyDefPath, testkit.ClarifyInputPath, testkit.ClarifyOutputPath} {
		if got := kwVersions(data.Versions, p); !slices.Equal(got, []int{1}) {
			t.Fatalf("versions of %s = %v", p, got)
		}
	}
}

func TestGetPlan(t *testing.T) {
	env := kwSetup(t)

	data, err := env.svc.Get("plan")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}

	if strings.TrimSpace(data.MD) != testkit.PlanDefV2 {
		t.Fatalf("MD = %q, want head v2", data.MD)
	}
	if data.Input != "" || data.Output != "" {
		t.Fatalf("plan input/output = %q / %q", data.Input, data.Output)
	}
	if got := kwVersions(data.Versions, testkit.PlanDefPath); !slices.Equal(got, []int{1, 2}) {
		t.Fatalf("plan versions = %v", got)
	}
	if data.Params["step"] != "plan" {
		t.Fatalf("params = %v", data.Params)
	}
}

func TestGetFollowsNewVersion(t *testing.T) {
	env := kwSetup(t)

	if _, err := env.vers.Save(version.SaveParams{Path: env.layout.StepOutput("plan", ".md"), Content: "# plan output\n", Step: "plan", Kind: "output"}); err != nil {
		t.Fatalf("Save: %v", err)
	}

	data, err := env.svc.Get("plan")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}

	if strings.TrimSpace(data.Output) != "# plan output" {
		t.Fatalf("Output = %q", data.Output)
	}
	if strings.TrimSpace(data.MD) != testkit.PlanDefV2 {
		t.Fatalf("MD = %q", data.MD)
	}
}

func TestRuns(t *testing.T) {
	ctx := context.Background()
	env := kwSetup(t)

	runs, err := env.svc.Runs()
	if err != nil || len(runs) != 0 {
		t.Fatalf("Runs on empty db = %+v, %v", runs, err)
	}

	runA, err := env.repo.CreateRun(ctx, "run_a")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}
	for _, step := range []string{"clarify", "plan"} {
		if err := env.repo.StartStep(ctx, runA.ID, step); err != nil {
			t.Fatalf("StartStep(%s): %v", step, err)
		}
	}
	if err := env.repo.FinishStep(ctx, runA.ID, "clarify", nil); err != nil {
		t.Fatalf("FinishStep: %v", err)
	}
	if err := env.repo.FinishRun(ctx, runA.ID, errors.New("stopped")); err != nil {
		t.Fatalf("FinishRun: %v", err)
	}

	runB, err := env.repo.CreateRun(ctx, "run_b")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}

	runs, err = env.svc.Runs()
	if err != nil {
		t.Fatalf("Runs: %v", err)
	}
	if len(runs) != 2 {
		t.Fatalf("runs = %d, want 2", len(runs))
	}

	byName := map[string]knowledge.Run{}
	for _, r := range runs {
		byName[r.Meta.Name] = r
	}

	a, ok := byName["run_a"]
	if !ok || a.Meta.ID != runA.ID {
		t.Fatalf("run_a = %+v, %v", a.Meta, ok)
	}
	if a.Meta.End == nil || a.Meta.Error != "stopped" {
		t.Fatalf("run_a meta = %+v", a.Meta)
	}

	steps := []string{}
	for _, s := range a.Steps {
		steps = append(steps, s.StepID)
	}
	slices.Sort(steps)
	if !slices.Equal(steps, []string{"clarify", "plan"}) {
		t.Fatalf("run_a steps = %v", steps)
	}
	for _, s := range a.Steps {
		if s.StepID == "plan" && strings.TrimSpace(s.MD) != testkit.PlanDefV2 {
			t.Fatalf("run_a plan MD = %q", s.MD)
		}
	}

	b, ok := byName["run_b"]
	if !ok || b.Meta.ID != runB.ID || len(b.Steps) != 0 || b.Meta.End != nil {
		t.Fatalf("run_b = %+v, %v", b, ok)
	}
	if b.Meta.Start.IsZero() {
		t.Fatalf("run_b start is zero")
	}
}

func TestCallRecorder(t *testing.T) {
	ctx := context.Background()
	env := kwSetup(t)

	run, err := env.repo.CreateRun(ctx, "run_a")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}

	rec := knowledge.NewCallRecorder(knowledge.RecorderParams{Root: env.root, Repo: env.repo, Layout: env.layout, FlowRunID: run.ID})

	records := []ai.CallRecord{
		{
			Scope:    ai.CallScope{StepID: "plan"},
			Request:  ai.Request{System: "sys-1", Prompt: "prompt-1"},
			Response: ai.Response{Text: "answer-1", Model: "model-x", Rounds: 2, ToolCalls: 1, Usage: ai.Usage{InputTokens: 11, OutputTokens: 22}, Duration: 1500 * time.Millisecond},
		},
		{
			Scope:    ai.CallScope{StepID: "plan"},
			Request:  ai.Request{Prompt: "prompt-2"},
			Response: ai.Response{Text: "answer-2"},
			Err:      errors.New("call failed"),
		},
		{
			Scope:    ai.CallScope{StepID: "implement", TaskID: 7},
			Request:  ai.Request{Prompt: "prompt-3"},
			Response: ai.Response{Text: "answer-3"},
		},
	}
	for _, r := range records {
		if err := rec.RecordCall(r); err != nil {
			t.Fatalf("RecordCall: %v", err)
		}
	}

	files := []struct {
		path string
		want string
	}{
		{env.layout.CallFile("plan", 0, 1, "request"), "prompt-1"},
		{env.layout.CallFile("plan", 0, 1, "response"), "answer-1"},
		{env.layout.CallFile("plan", 0, 2, "request"), "prompt-2"},
		{env.layout.CallFile("plan", 0, 2, "response"), "answer-2"},
		{env.layout.CallFile("implement", 7, 1, "request"), "prompt-3"},
		{env.layout.CallFile("implement", 7, 1, "response"), "answer-3"},
	}
	for _, f := range files {
		got, err := env.root.ReadFile(f.path)
		if err != nil || !strings.Contains(got, f.want) {
			t.Fatalf("call file %s = %q, %v; want it to contain %q", f.path, got, err, f.want)
		}
	}

	plan, err := env.repo.Queries().ViewListAICalls(ctx, db_sdk.ViewListAICallsParams{FlowRunID: run.ID, StepID: "plan"})
	if err != nil {
		t.Fatalf("ViewListAICalls: %v", err)
	}
	if len(plan) != 2 {
		t.Fatalf("plan calls = %d, want 2", len(plan))
	}

	first := plan[0]
	if first.Seq != 1 || first.TaskID != 0 || first.Model != "model-x" || first.InputTokens != 11 || first.OutputTokens != 22 || first.Rounds != 2 || first.ToolCalls != 1 || first.DurationMs != 1500 || first.Error != "" {
		t.Fatalf("first call row = %+v", first)
	}
	if first.RequestPath != env.layout.CallFile("plan", 0, 1, "request") || first.ResponsePath != env.layout.CallFile("plan", 0, 1, "response") {
		t.Fatalf("first call paths = %q, %q", first.RequestPath, first.ResponsePath)
	}
	if plan[1].Seq != 2 || !strings.Contains(plan[1].Error, "call failed") {
		t.Fatalf("second call row = %+v", plan[1])
	}

	impl, err := env.repo.Queries().ViewListAICalls(ctx, db_sdk.ViewListAICallsParams{FlowRunID: run.ID, StepID: "implement"})
	if err != nil || len(impl) != 1 || impl[0].TaskID != 7 || impl[0].Seq != 1 {
		t.Fatalf("implement calls = %+v, %v", impl, err)
	}
}

func TestCallRecorderThroughRecordingClient(t *testing.T) {
	ctx := context.Background()
	env := kwSetup(t)

	run, err := env.repo.CreateRun(ctx, "run_a")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}

	rec := knowledge.NewCallRecorder(knowledge.RecorderParams{Root: env.root, Repo: env.repo, Layout: env.layout, FlowRunID: run.ID})
	client := ai.NewRecordingClient(ai.NewMockText("mock answer"), rec)

	resp, err := client.Run(ai.WithCallScope(ctx, ai.CallScope{StepID: "clarify"}), ai.Request{Prompt: "what?"})
	if err != nil || resp.Text != "mock answer" {
		t.Fatalf("Run = %+v, %v", resp, err)
	}

	got, err := env.root.ReadFile(env.layout.CallFile("clarify", 0, 1, "response"))
	if err != nil || !strings.Contains(got, "mock answer") {
		t.Fatalf("response file = %q, %v", got, err)
	}

	calls, err := env.repo.Queries().ViewListAICalls(ctx, db_sdk.ViewListAICallsParams{FlowRunID: run.ID, StepID: "clarify"})
	if err != nil || len(calls) != 1 {
		t.Fatalf("calls = %+v, %v", calls, err)
	}
}
