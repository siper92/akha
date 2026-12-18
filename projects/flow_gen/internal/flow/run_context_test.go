package flow_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	"github.com/siper92/akha/projects/flow_gen/internal/runctx"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/testkit"
)

func rcDefs(prefix string) fstest.MapFS {
	return fstest.MapFS{
		prefix + "1.clarify/clarify.md": {Data: []byte("# clarify def")},
		prefix + "2.plan/plan.md":       {Data: []byte("# plan def")},
	}
}

func rcOpen(t *testing.T, p flow.RunContextParams) *flow.RunContext {
	t.Helper()

	rc, err := flow.NewRunContext(context.Background(), p)
	if err != nil {
		t.Fatalf("NewRunContext: %v", err)
	}
	t.Cleanup(func() { _ = rc.Close() })

	return rc
}

func rcRead(t *testing.T, rc *flow.RunContext, name string) string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(rc.RootDir, filepath.FromSlash(name)))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}

	return string(data)
}

func TestNewRunContextLayout(t *testing.T) {
	cases := []struct {
		name string
		defs fstest.MapFS
	}{
		{"rooted at step folders", rcDefs("")},
		{"with steps folder", rcDefs("steps/")},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			base := t.TempDir()
			rc := rcOpen(t, flow.RunContextParams{BasePath: base, StepDefs: tc.defs, TaskInput: "build it", FlowID: "flow_a", StartStep: flow.StepID("plan")})

			if rc.FlowID != "flow_a" || rc.RootDir != filepath.Join(base, "flow_a") {
				t.Fatalf("flow id / root = %q / %q", rc.FlowID, rc.RootDir)
			}
			if rc.ExecDir != "exec/flow_a" || rc.Layout.Flow != "flow_a" || rc.Layout != runctx.NewLayout("flow_a") {
				t.Fatalf("exec dir / layout = %q / %+v", rc.ExecDir, rc.Layout)
			}
			if rc.TaskInput != "build it" || rc.StartStep != flow.StepID("plan") {
				t.Fatalf("task input / start step = %q / %q", rc.TaskInput, rc.StartStep)
			}
			if rc.Repo == nil || rc.Store == nil || rc.Versions == nil || rc.VirtualFS == nil || rc.StepDefs == nil {
				t.Fatalf("run context has nil members: %+v", rc)
			}
			if rc.Store != db.Store(rc.Repo) {
				t.Fatalf("Store and Repo are different objects")
			}

			if _, err := os.Stat(filepath.Join(rc.RootDir, runctx.DBFile)); err != nil {
				t.Fatalf("db file: %v", err)
			}
			if _, err := os.Stat(filepath.Join(rc.RootDir, runctx.MetaFileName)); err != nil {
				t.Fatalf("meta file: %v", err)
			}

			if got := rcRead(t, rc, "prompts/1.clarify/clarify.md"); got != "# clarify def" {
				t.Fatalf("clarify def = %q", got)
			}
			if got := rcRead(t, rc, "prompts/2.plan/plan.md"); got != "# plan def" {
				t.Fatalf("plan def = %q", got)
			}
			if got := rcRead(t, rc, runctx.SnapshotPath("prompts/2.plan/plan.md", 1)); got != "# plan def" {
				t.Fatalf("plan snapshot = %q", got)
			}
			if got := rcRead(t, rc, runctx.FlowInputFile); got != "build it" {
				t.Fatalf("flow input = %q", got)
			}
			if got := rcRead(t, rc, runctx.SnapshotPath(runctx.FlowInputFile, 1)); got != "build it" {
				t.Fatalf("flow input snapshot = %q", got)
			}

			meta, err := rc.Versions.Meta()
			if err != nil {
				t.Fatalf("Meta: %v", err)
			}
			if meta.Context != "flow_a" || meta.Kind != "site" {
				t.Fatalf("meta header = %q / %q", meta.Context, meta.Kind)
			}
			if len(meta.Files) != 3 {
				t.Fatalf("meta files = %+v", meta.Files)
			}

			for _, want := range []struct{ path, step string }{{"prompts/1.clarify/clarify.md", "clarify"}, {"prompts/2.plan/plan.md", "plan"}} {
				e, ok := meta.Entry(want.path)
				if !ok || e.Step != want.step || e.Kind != "def" || e.Head != 1 {
					t.Fatalf("def entry %s = %+v, %v", want.path, e, ok)
				}
				if e.Versions[0].Meta != "by[init]" {
					t.Fatalf("def meta = %q, want by[init]", e.Versions[0].Meta)
				}
			}

			in, ok := meta.Entry(runctx.FlowInputFile)
			if !ok || in.Kind != "input" || in.Step != "" || in.Head != 1 {
				t.Fatalf("flow input entry = %+v, %v", in, ok)
			}

			row, err := rc.Repo.RunContext(ctx, "flow_a")
			if err != nil || row.Name != "flow_a" {
				t.Fatalf("run context row = %+v, %v", row, err)
			}

			fv, err := rc.Repo.LatestFileVersion(ctx, "prompts/2.plan/plan.md")
			if err != nil || fv.Version != 1 || fv.RunContextID != row.ID || fv.Kind != "def" || fv.StepID != "plan" {
				t.Fatalf("plan def row = %+v, %v", fv, err)
			}
		})
	}
}

func TestRunContextInitIdempotent(t *testing.T) {
	ctx := context.Background()
	rc := rcOpen(t, flow.RunContextParams{BasePath: t.TempDir(), StepDefs: rcDefs(""), TaskInput: "build it", FlowID: "flow_a"})

	if err := rc.Init(ctx); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if err := rc.Init(ctx); err != nil {
		t.Fatalf("Init again: %v", err)
	}

	for _, p := range []string{"prompts/1.clarify/clarify.md", "prompts/2.plan/plan.md", runctx.FlowInputFile} {
		head, err := rc.Versions.Head(p)
		if err != nil || head.Version != 1 {
			t.Fatalf("head of %s = %+v, %v", p, head, err)
		}

		rows, err := rc.Repo.FileVersions(ctx, p)
		if err != nil || len(rows) != 1 {
			t.Fatalf("rows of %s = %d, %v", p, len(rows), err)
		}
	}
}

func TestNewRunContextDBFile(t *testing.T) {
	rc := rcOpen(t, flow.RunContextParams{BasePath: t.TempDir(), FlowID: "flow_a", DBFile: "custom.db"})

	if _, err := os.Stat(filepath.Join(rc.RootDir, "custom.db")); err != nil {
		t.Fatalf("custom db file: %v", err)
	}
}

func TestNewRunContextGeneratedName(t *testing.T) {
	base := t.TempDir()
	rc := rcOpen(t, flow.RunContextParams{BasePath: base})

	if !strings.HasPrefix(rc.FlowID, "site_gen_") {
		t.Fatalf("generated flow id = %q", rc.FlowID)
	}
	if rc.RootDir != filepath.Join(base, rc.FlowID) {
		t.Fatalf("root = %q", rc.RootDir)
	}
	if info, err := os.Stat(rc.RootDir); err != nil || !info.IsDir() {
		t.Fatalf("root dir: %v", err)
	}
}

func TestNewRunContextEmpty(t *testing.T) {
	rc := rcOpen(t, flow.RunContextParams{BasePath: t.TempDir(), FlowID: "flow_a"})

	meta, err := rc.Versions.Meta()
	if err != nil {
		t.Fatalf("Meta: %v", err)
	}
	if len(meta.Files) != 0 {
		t.Fatalf("files without defs and input = %+v", meta.Files)
	}
}

func TestRunContextResume(t *testing.T) {
	ctx := context.Background()
	base := t.TempDir()

	first, err := flow.NewRunContext(ctx, flow.RunContextParams{BasePath: base, StepDefs: rcDefs(""), TaskInput: "build it", FlowID: "flow_a"})
	if err != nil {
		t.Fatalf("NewRunContext: %v", err)
	}
	firstRow, err := first.Repo.RunContext(ctx, "flow_a")
	if err != nil {
		t.Fatalf("RunContext: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	changed := fstest.MapFS{
		"1.clarify/clarify.md": {Data: []byte("# clarify changed")},
		"2.plan/plan.md":       {Data: []byte("# plan changed")},
		"3.tasks/tasks.md":     {Data: []byte("# tasks def")},
	}
	second := rcOpen(t, flow.RunContextParams{BasePath: base, StepDefs: changed, TaskInput: "build it", FlowID: "flow_a"})

	row, err := second.Repo.RunContext(ctx, "flow_a")
	if err != nil || row.ID != firstRow.ID {
		t.Fatalf("resumed run context row = %+v, %v; want id %d", row, err, firstRow.ID)
	}

	if got := rcRead(t, second, "prompts/1.clarify/clarify.md"); got != "# clarify def" {
		t.Fatalf("existing def overwritten on resume: %q", got)
	}

	head, err := second.Versions.Head("prompts/2.plan/plan.md")
	if err != nil || head.Version != 1 {
		t.Fatalf("plan head after resume = %+v, %v", head, err)
	}

	tasks, err := second.Versions.Head("prompts/3.tasks/tasks.md")
	if err != nil || tasks.Version != 1 {
		t.Fatalf("new def on resume = %+v, %v", tasks, err)
	}
	if got := rcRead(t, second, "prompts/3.tasks/tasks.md"); got != "# tasks def" {
		t.Fatalf("tasks def = %q", got)
	}

	rows, err := second.Repo.FileVersions(ctx, "prompts/1.clarify/clarify.md")
	if err != nil || len(rows) != 1 {
		t.Fatalf("clarify rows after resume = %d, %v", len(rows), err)
	}
}

func TestRunContextResumeFixture(t *testing.T) {
	ctx := context.Background()
	dir := testkit.RunContextDir(t)

	defs := fstest.MapFS{
		"1.clarify/clarify.md": {Data: []byte("# other clarify")},
		"2.plan/plan.md":       {Data: []byte("# other plan")},
	}
	rc := rcOpen(t, flow.RunContextParams{BasePath: filepath.Dir(dir), StepDefs: defs, FlowID: testkit.CtxBasic})

	if rc.RootDir != dir {
		t.Fatalf("root = %q, want %q", rc.RootDir, dir)
	}

	head, err := rc.Versions.Head(testkit.PlanDefPath)
	if err != nil || head.Version != testkit.CtxBasicPlanHead {
		t.Fatalf("plan head = %+v, %v", head, err)
	}

	content, err := rc.Versions.Read(testkit.PlanDefPath, 0)
	if err != nil || strings.TrimSpace(content) != testkit.PlanDefV2 {
		t.Fatalf("plan content = %q, %v", content, err)
	}

	meta, err := rc.Versions.Meta()
	if err != nil || meta.Context != testkit.CtxBasic || len(meta.Files) != testkit.CtxBasicFileCount {
		t.Fatalf("meta = %+v, %v", meta, err)
	}

	if _, err := rc.Repo.RunContext(ctx, testkit.CtxBasic); err != nil {
		t.Fatalf("run context row: %v", err)
	}
}

func TestRunContextClose(t *testing.T) {
	ctx := context.Background()

	rc, err := flow.NewRunContext(ctx, flow.RunContextParams{BasePath: t.TempDir(), FlowID: "flow_a"})
	if err != nil {
		t.Fatalf("NewRunContext: %v", err)
	}

	if err := rc.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	if _, err := rc.Repo.RunContext(ctx, "flow_a"); err == nil {
		t.Fatalf("repository usable after Close")
	}
}
