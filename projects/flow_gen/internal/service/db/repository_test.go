package db_test

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	db_sdk "github.com/siper92/akha/projects/flow_gen/internal/sdk/db-sdk"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/testkit"
)

func repoSave(t *testing.T, repo db.Repository, rcID int64, path string, step string, kind string, sum string) db_sdk.FileVersion {
	t.Helper()

	row, err := repo.SaveFileVersion(context.Background(), db.FileVersionInput{
		RunContextID: rcID,
		Path:         path,
		Step:         step,
		Kind:         kind,
		Key:          "kind[" + kind + "],step[" + step + "]",
		Meta:         "by[test]",
		Checksum:     sum,
		Snapshot:     ".versions/" + path + "/" + sum,
	})
	if err != nil {
		t.Fatalf("SaveFileVersion(%s): %v", path, err)
	}

	return row
}

func repoContext(t *testing.T, repo db.Repository) db_sdk.RunContext {
	t.Helper()

	rc, err := repo.EnsureRunContext(context.Background(), "ctx_a", "site")
	if err != nil {
		t.Fatalf("EnsureRunContext: %v", err)
	}

	return rc
}

func TestOpenRepositoryCreatesFile(t *testing.T) {
	dir := t.TempDir()
	testkit.OpenRepo(t, dir)

	if _, err := os.Stat(filepath.Join(dir, testkit.DBFileName)); err != nil {
		t.Fatalf("db file: %v", err)
	}
}

func TestOpenRepositoryReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "nested", "gen.db")

	repo, err := db.OpenRepository(ctx, path)
	if err != nil {
		t.Fatalf("OpenRepository: %v", err)
	}
	rc, err := repo.EnsureRunContext(ctx, "ctx_a", "site")
	if err != nil {
		t.Fatalf("EnsureRunContext: %v", err)
	}
	if err := repo.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	again, err := db.OpenRepository(ctx, path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	t.Cleanup(func() { _ = again.Close() })

	got, err := again.RunContext(ctx, "ctx_a")
	if err != nil || got.ID != rc.ID {
		t.Fatalf("RunContext after reopen = %+v, %v", got, err)
	}
}

func TestEnsureRunContextIdempotent(t *testing.T) {
	ctx := context.Background()
	repo := testkit.OpenRepo(t, t.TempDir())

	first, err := repo.EnsureRunContext(ctx, "ctx_a", "site")
	if err != nil {
		t.Fatalf("EnsureRunContext: %v", err)
	}
	if first.ID == 0 || first.Name != "ctx_a" || first.Kind != "site" || first.LayoutVersion != 1 {
		t.Fatalf("first = %+v", first)
	}

	second, err := repo.EnsureRunContext(ctx, "ctx_a", "site")
	if err != nil {
		t.Fatalf("EnsureRunContext again: %v", err)
	}
	if second.ID != first.ID {
		t.Fatalf("ids differ: %d != %d", second.ID, first.ID)
	}

	other, err := repo.EnsureRunContext(ctx, "ctx_b", "site")
	if err != nil {
		t.Fatalf("EnsureRunContext other: %v", err)
	}
	if other.ID == first.ID {
		t.Fatalf("different names share id %d", other.ID)
	}

	got, err := repo.RunContext(ctx, "ctx_a")
	if err != nil || got.ID != first.ID {
		t.Fatalf("RunContext = %+v, %v", got, err)
	}

	all, err := repo.Queries().ListRunContexts(ctx)
	if err != nil || len(all) != 2 {
		t.Fatalf("ListRunContexts = %d, %v", len(all), err)
	}

	if _, err := repo.RunContext(ctx, "missing"); !errors.Is(err, db.ErrNotFound) {
		t.Fatalf("RunContext(missing) err = %v, want ErrNotFound", err)
	}
}

func TestSaveFileVersionIncrements(t *testing.T) {
	ctx := context.Background()
	repo := testkit.OpenRepo(t, t.TempDir())
	rc := repoContext(t, repo)

	a1 := repoSave(t, repo, rc.ID, "prompts/2.plan/plan.md", "plan", "def", "s1")
	a2 := repoSave(t, repo, rc.ID, "prompts/2.plan/plan.md", "plan", "def", "s2")
	b1 := repoSave(t, repo, rc.ID, "exec/f/plan_output.md", "plan", "output", "s3")

	if a1.Version != 1 || a2.Version != 2 || b1.Version != 1 {
		t.Fatalf("versions = %d, %d, %d; want 1, 2, 1", a1.Version, a2.Version, b1.Version)
	}

	if a1.ID == 0 || a1.ID == a2.ID {
		t.Fatalf("ids = %d, %d", a1.ID, a2.ID)
	}

	if a2.RunContextID != rc.ID || a2.StepID != "plan" || a2.Kind != "def" || a2.VersionKey != "kind[def],step[plan]" || a2.Meta != "by[test]" || a2.Checksum != "s2" || a2.SnapshotPath != ".versions/prompts/2.plan/plan.md/s2" {
		t.Fatalf("row fields = %+v", a2)
	}

	latest, err := repo.LatestFileVersion(ctx, "prompts/2.plan/plan.md")
	if err != nil || latest.Version != 2 || latest.ID != a2.ID {
		t.Fatalf("LatestFileVersion = %+v, %v", latest, err)
	}

	v1, err := repo.FileVersion(ctx, "prompts/2.plan/plan.md", 1)
	if err != nil || v1.ID != a1.ID || v1.Checksum != "s1" {
		t.Fatalf("FileVersion(1) = %+v, %v", v1, err)
	}

	list, err := repo.FileVersions(ctx, "prompts/2.plan/plan.md")
	if err != nil {
		t.Fatalf("FileVersions: %v", err)
	}
	if len(list) != 2 || list[0].Version != 2 || list[1].Version != 1 {
		t.Fatalf("FileVersions order = %+v", list)
	}
}

func TestFileVersionNotFound(t *testing.T) {
	ctx := context.Background()
	repo := testkit.OpenRepo(t, t.TempDir())
	rc := repoContext(t, repo)
	repoSave(t, repo, rc.ID, "a.md", "plan", "def", "s1")

	if _, err := repo.LatestFileVersion(ctx, "missing.md"); !errors.Is(err, db.ErrNotFound) {
		t.Fatalf("LatestFileVersion(missing) err = %v", err)
	}

	if _, err := repo.FileVersion(ctx, "a.md", 9); !errors.Is(err, db.ErrNotFound) {
		t.Fatalf("FileVersion(a.md, 9) err = %v", err)
	}

	list, err := repo.FileVersions(ctx, "missing.md")
	if err != nil || len(list) != 0 {
		t.Fatalf("FileVersions(missing) = %v, %v", list, err)
	}
}

func TestBindStepVersionUpsert(t *testing.T) {
	ctx := context.Background()
	repo := testkit.OpenRepo(t, t.TempDir())
	rc := repoContext(t, repo)

	run, err := repo.CreateRun(ctx, "run_a")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}

	v1 := repoSave(t, repo, rc.ID, "exec/f/plan_output.md", "plan", "output", "s1")
	v2 := repoSave(t, repo, rc.ID, "exec/f/plan_output.md", "plan", "output", "s2")
	in := repoSave(t, repo, rc.ID, "exec/f/plan_input.md", "plan", "input", "s3")

	if err := repo.BindStepVersion(ctx, run.ID, "plan", "output", v1.ID); err != nil {
		t.Fatalf("BindStepVersion: %v", err)
	}
	if err := repo.BindStepVersion(ctx, run.ID, "plan", "output", v2.ID); err != nil {
		t.Fatalf("BindStepVersion rebind: %v", err)
	}
	if err := repo.BindStepVersion(ctx, run.ID, "plan", "output", v2.ID); err != nil {
		t.Fatalf("BindStepVersion repeat: %v", err)
	}
	if err := repo.BindStepVersion(ctx, run.ID, "plan", "input", in.ID); err != nil {
		t.Fatalf("BindStepVersion input: %v", err)
	}

	refs, err := repo.Queries().ViewListStepRefs(ctx, run.ID)
	if err != nil {
		t.Fatalf("ViewListStepRefs: %v", err)
	}
	if len(refs) != 2 {
		t.Fatalf("refs = %+v, want 2", refs)
	}

	if refs[0].Role != "input" || refs[0].FileVersionID != in.ID || refs[0].Path != "exec/f/plan_input.md" {
		t.Fatalf("input ref = %+v", refs[0])
	}
	if refs[1].Role != "output" || refs[1].FileVersionID != v2.ID || refs[1].Version != 2 || refs[1].StepID != "plan" {
		t.Fatalf("output ref = %+v", refs[1])
	}

	other, err := repo.Queries().ViewListStepRefs(ctx, run.ID+100)
	if err != nil || len(other) != 0 {
		t.Fatalf("refs of other run = %+v, %v", other, err)
	}
}

func TestRecordCall(t *testing.T) {
	ctx := context.Background()
	repo := testkit.OpenRepo(t, t.TempDir())

	run, err := repo.CreateRun(ctx, "run_a")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}

	rows := []db.CallRow{
		{FlowRunID: run.ID, StepID: "implement", TaskID: 2, Seq: 1, Model: "m", InputTokens: 10, OutputTokens: 20, ToolCalls: 3, Rounds: 2, DurationMs: 150, RequestPath: "r2_1", ResponsePath: "s2_1"},
		{FlowRunID: run.ID, StepID: "implement", TaskID: 1, Seq: 2, Error: "boom", RequestPath: "r1_2", ResponsePath: "s1_2"},
		{FlowRunID: run.ID, StepID: "implement", TaskID: 1, Seq: 1, RequestPath: "r1_1", ResponsePath: "s1_1"},
		{FlowRunID: run.ID, StepID: "clarify", Seq: 1, RequestPath: "c", ResponsePath: "c"},
	}
	for _, r := range rows {
		if err := repo.RecordCall(ctx, r); err != nil {
			t.Fatalf("RecordCall(%+v): %v", r, err)
		}
	}

	if err := repo.RecordCall(ctx, rows[0]); err == nil {
		t.Fatalf("duplicate (run, step, task, seq) accepted")
	}

	calls, err := repo.Queries().ViewListAICalls(ctx, db_sdk.ViewListAICallsParams{FlowRunID: run.ID, StepID: "implement"})
	if err != nil {
		t.Fatalf("ViewListAICalls: %v", err)
	}
	if len(calls) != 3 {
		t.Fatalf("calls = %d, want 3", len(calls))
	}

	order := [][2]int64{{1, 1}, {1, 2}, {2, 1}}
	for i, want := range order {
		if calls[i].TaskID != want[0] || calls[i].Seq != want[1] {
			t.Fatalf("call %d = task %d seq %d, want %v", i, calls[i].TaskID, calls[i].Seq, want)
		}
	}

	last := calls[2]
	if last.Model != "m" || last.InputTokens != 10 || last.OutputTokens != 20 || last.ToolCalls != 3 || last.Rounds != 2 || last.DurationMs != 150 || last.RequestPath != "r2_1" || last.ResponsePath != "s2_1" {
		t.Fatalf("call fields = %+v", last)
	}
	if calls[1].Error != "boom" {
		t.Fatalf("error column = %q", calls[1].Error)
	}
}

func TestOpenReadOnly(t *testing.T) {
	ctx := context.Background()

	if _, err := db.OpenReadOnly(ctx, filepath.Join(t.TempDir(), "missing.db")); err == nil {
		t.Fatalf("OpenReadOnly(missing) succeeded")
	} else if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("OpenReadOnly(missing) err = %v, want fs.ErrNotExist", err)
	}

	dir := t.TempDir()
	path := filepath.Join(dir, testkit.DBFileName)
	repo, err := db.OpenRepository(ctx, path)
	if err != nil {
		t.Fatalf("OpenRepository: %v", err)
	}
	rc := repoContext(t, repo)
	repoSave(t, repo, rc.ID, "a.md", "plan", "def", "s1")
	if err := repo.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	ro, err := db.OpenReadOnly(ctx, path)
	if err != nil {
		t.Fatalf("OpenReadOnly: %v", err)
	}
	t.Cleanup(func() { _ = ro.Close() })

	row, err := ro.LatestFileVersion(ctx, "a.md")
	if err != nil || row.Version != 1 {
		t.Fatalf("read only LatestFileVersion = %+v, %v", row, err)
	}

	if _, err := ro.SaveFileVersion(ctx, db.FileVersionInput{RunContextID: rc.ID, Path: "b.md", Key: "v[1]", Checksum: "x", Snapshot: "x"}); err == nil {
		t.Fatalf("write through read only repository succeeded")
	}
}

func TestViewQueries(t *testing.T) {
	ctx := context.Background()
	repo := testkit.OpenRepo(t, t.TempDir())
	rc := repoContext(t, repo)

	repoSave(t, repo, rc.ID, "prompts/2.plan/plan.md", "plan", "def", "p1")
	repoSave(t, repo, rc.ID, "prompts/2.plan/plan.md", "plan", "def", "p2")
	repoSave(t, repo, rc.ID, "exec/f/plan_output.md", "plan", "output", "o1")
	repoSave(t, repo, rc.ID, "prompts/1.clarify/clarify.md", "clarify", "def", "c1")

	q := repo.Queries()

	heads, err := q.ViewHeadFiles(ctx)
	if err != nil {
		t.Fatalf("ViewHeadFiles: %v", err)
	}
	if len(heads) != 3 {
		t.Fatalf("heads = %d, want 3", len(heads))
	}
	for _, h := range heads {
		if h.Path == "prompts/2.plan/plan.md" && h.Version != 2 {
			t.Fatalf("plan head = %d", h.Version)
		}
	}
	if heads[0].StepID != "clarify" {
		t.Fatalf("heads not ordered by step: %+v", heads)
	}

	stepFiles, err := q.ViewListStepFiles(ctx, "plan")
	if err != nil {
		t.Fatalf("ViewListStepFiles: %v", err)
	}
	if len(stepFiles) != 3 || stepFiles[0].Kind != "def" || stepFiles[0].Version != 2 || stepFiles[1].Version != 1 || stepFiles[2].Kind != "output" {
		t.Fatalf("step files = %+v", stepFiles)
	}

	counts, err := q.ViewStepVersionCounts(ctx)
	if err != nil {
		t.Fatalf("ViewStepVersionCounts: %v", err)
	}
	if len(counts) != 2 || counts[0].StepID != "clarify" || counts[0].Versions != 1 || counts[1].StepID != "plan" || counts[1].Versions != 3 || counts[1].Head != 2 {
		t.Fatalf("counts = %+v", counts)
	}

	found, err := q.ViewSearchVersions(ctx, "%plan_output%")
	if err != nil {
		t.Fatalf("ViewSearchVersions: %v", err)
	}
	if len(found) != 1 || found[0].Path != "exec/f/plan_output.md" {
		t.Fatalf("search = %+v", found)
	}

	byKey, err := q.ViewSearchVersions(ctx, "%step[clarify]%")
	if err != nil || len(byKey) != 1 {
		t.Fatalf("search by key = %+v, %v", byKey, err)
	}
}
