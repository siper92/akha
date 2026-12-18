package version_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/siper92/akha/projects/flow_gen/internal/runctx"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/version"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
	"github.com/siper92/akha/projects/flow_gen/internal/testkit"
	"github.com/siper92/akha/projects/flow_gen/internal/versionkey"
)

const verOutputPath = "exec/flow_a/plan_output.md"

func verSum(content string) string {
	sum := sha256.Sum256([]byte(content))

	return hex.EncodeToString(sum[:])
}

func verMemory(t *testing.T) (version.Service, vfs.FSService) {
	t.Helper()

	root := vfs.NewMemory[string]()
	svc, err := version.New(version.Params{Root: root, Context: "flow_a", Kind: "site"})
	if err != nil {
		t.Fatalf("version.New: %v", err)
	}

	return svc, root
}

type verDisk struct {
	svc  version.Service
	root vfs.FSService
	repo db.Repository
	rcID int64
	dir  string
}

func verOnDisk(t *testing.T, dir string, name string) verDisk {
	t.Helper()

	root, err := vfs.NewDisk(dir)
	if err != nil {
		t.Fatalf("NewDisk: %v", err)
	}

	repo := testkit.OpenRepo(t, dir)
	rc, err := repo.EnsureRunContext(context.Background(), name, "site")
	if err != nil {
		t.Fatalf("EnsureRunContext: %v", err)
	}

	svc, err := version.New(version.Params{Root: root, Store: repo, RunContextID: rc.ID, Context: name, Kind: "site"})
	if err != nil {
		t.Fatalf("version.New: %v", err)
	}

	return verDisk{svc: svc, root: root, repo: repo, rcID: rc.ID, dir: dir}
}

func verMustSave(t *testing.T, svc version.Service, p version.SaveParams) version.Saved {
	t.Helper()

	saved, err := svc.Save(p)
	if err != nil {
		t.Fatalf("Save(%s): %v", p.Path, err)
	}

	return saved
}

func verMustKey(t *testing.T, s string) versionkey.Key {
	t.Helper()

	k, err := versionkey.Parse(s)
	if err != nil {
		t.Fatalf("Parse(%q): %v", s, err)
	}

	return k
}

func TestSaveNilStore(t *testing.T) {
	svc, root := verMemory(t)

	first := verMustSave(t, svc, version.SaveParams{Path: verOutputPath, Content: "first", Step: "plan", Kind: "output", Meta: verMustKey(t, "by[test]")})
	second := verMustSave(t, svc, version.SaveParams{Path: verOutputPath, Content: "second", Step: "plan", Kind: "output"})

	cases := []struct {
		saved    version.Saved
		version  int
		key      string
		snapshot string
		content  string
	}{
		{first, 1, "kind[output],step[plan],v[1]", ".versions/exec/flow_a/plan_output.md/v1.md", "first"},
		{second, 2, "kind[output],step[plan],v[2]", ".versions/exec/flow_a/plan_output.md/v2.md", "second"},
	}

	for _, tc := range cases {
		s := tc.saved
		if s.Path != verOutputPath || s.Version != tc.version || s.Snapshot != tc.snapshot {
			t.Fatalf("saved = %+v", s)
		}
		if s.Key == nil || s.Key.String() != tc.key {
			t.Fatalf("key = %v, want %q", s.Key, tc.key)
		}
		if s.Checksum != verSum(tc.content) {
			t.Fatalf("checksum = %q, want sha256 of %q", s.Checksum, tc.content)
		}
		if s.Created.IsZero() || s.Created.Location() != time.UTC {
			t.Fatalf("created = %v", s.Created)
		}
		if s.GetVersion() != strconv.Itoa(tc.version) {
			t.Fatalf("GetVersion = %q", s.GetVersion())
		}
		if !s.GetCreateTime().Equal(s.Created) {
			t.Fatalf("GetCreateTime = %v", s.GetCreateTime())
		}

		snap, err := root.ReadFile(tc.snapshot)
		if err != nil || snap != tc.content {
			t.Fatalf("snapshot %s = %q, %v", tc.snapshot, snap, err)
		}
	}

	if first.Meta == nil || first.Meta.String() != "by[test]" {
		t.Fatalf("meta = %v", first.Meta)
	}

	head, err := root.ReadFile(verOutputPath)
	if err != nil || head != "second" {
		t.Fatalf("head file = %q, %v", head, err)
	}

	meta, err := svc.Meta()
	if err != nil {
		t.Fatalf("Meta: %v", err)
	}
	if meta.Context != "flow_a" || meta.Kind != "site" || meta.Schema != 1 {
		t.Fatalf("meta header = %+v", meta)
	}

	entry, ok := meta.Entry(verOutputPath)
	if !ok || entry.Head != 2 || entry.Step != "plan" || entry.Kind != "output" || len(entry.Versions) != 2 {
		t.Fatalf("entry = %+v, %v", entry, ok)
	}
	if entry.Versions[0].Meta != "by[test]" || entry.Versions[0].Key != "kind[output],step[plan],v[1]" || entry.Versions[1].Snapshot != second.Snapshot {
		t.Fatalf("entry versions = %+v", entry.Versions)
	}

	persisted, err := runctx.ReadMeta(root)
	if err != nil || len(persisted.Files) != 1 {
		t.Fatalf("persisted meta = %+v, %v", persisted, err)
	}

	if err := svc.Reconcile(); err != nil {
		t.Fatalf("Reconcile without store: %v", err)
	}
}

func TestSaveVersionPerPath(t *testing.T) {
	svc, _ := verMemory(t)

	a1 := verMustSave(t, svc, version.SaveParams{Path: "a.md", Content: "a", Kind: "def", Step: "plan"})
	b1 := verMustSave(t, svc, version.SaveParams{Path: "b.md", Content: "b", Kind: "def", Step: "clarify"})
	a2 := verMustSave(t, svc, version.SaveParams{Path: "a.md", Content: "a2", Kind: "def", Step: "plan"})

	if a1.Version != 1 || b1.Version != 1 || a2.Version != 2 {
		t.Fatalf("versions = %d, %d, %d", a1.Version, b1.Version, a2.Version)
	}

	meta, err := svc.Meta()
	if err != nil {
		t.Fatalf("Meta: %v", err)
	}
	if len(meta.Files) != 2 || meta.Files[0].Path != "a.md" || meta.Files[1].Path != "b.md" {
		t.Fatalf("files = %+v", meta.Files)
	}
}

func TestSaveWithoutStepKeyHasNoStep(t *testing.T) {
	svc, _ := verMemory(t)

	saved := verMustSave(t, svc, version.SaveParams{Path: runctx.FlowInputFile, Content: "in", Kind: "input"})
	if saved.Key.String() != "kind[input],v[1]" {
		t.Fatalf("key = %q", saved.Key.String())
	}
	if saved.Snapshot != ".versions/exec/flow_input/v1" {
		t.Fatalf("snapshot = %q", saved.Snapshot)
	}
}

func TestHeadVersionsRead(t *testing.T) {
	svc, _ := verMemory(t)

	for _, c := range []string{"one", "two", "three"} {
		verMustSave(t, svc, version.SaveParams{Path: verOutputPath, Content: c, Step: "plan", Kind: "output"})
	}

	head, err := svc.Head(verOutputPath)
	if err != nil || head.Version != 3 {
		t.Fatalf("Head = %+v, %v", head, err)
	}

	all, err := svc.Versions(verOutputPath)
	if err != nil || len(all) != 3 {
		t.Fatalf("Versions = %d, %v", len(all), err)
	}
	for i, s := range all {
		if s.Version != i+1 {
			t.Fatalf("Versions not ascending: %d at %d", s.Version, i)
		}
	}

	cases := []struct {
		version int
		want    string
	}{
		{0, "three"},
		{1, "one"},
		{2, "two"},
		{3, "three"},
	}
	for _, tc := range cases {
		got, err := svc.Read(verOutputPath, tc.version)
		if err != nil || got != tc.want {
			t.Fatalf("Read(%d) = %q, %v; want %q", tc.version, got, err, tc.want)
		}
	}

	if _, err := svc.Read(verOutputPath, 9); err == nil {
		t.Fatalf("Read of unknown version succeeded")
	}
	if _, err := svc.Head("missing.md"); err == nil {
		t.Fatalf("Head of unknown path succeeded")
	}
	if _, err := svc.Versions("missing.md"); err == nil {
		t.Fatalf("Versions of unknown path succeeded")
	}
}

func TestVersionInfo(t *testing.T) {
	svc, _ := verMemory(t)
	verMustSave(t, svc, version.SaveParams{Path: verOutputPath, Content: "one", Step: "plan", Kind: "output"})
	verMustSave(t, svc, version.SaveParams{Path: verOutputPath, Content: "two", Step: "plan", Kind: "output"})

	byVersion, err := versionkey.New(map[string]string{versionkey.KeyPath: verOutputPath, versionkey.KeyVersion: "1"})
	if err != nil {
		t.Fatalf("key: %v", err)
	}
	info, err := svc.GetVersionInfo(byVersion)
	if err != nil || info.GetVersion() != "1" {
		t.Fatalf("GetVersionInfo(v1) = %v, %v", info, err)
	}

	headKey, _ := versionkey.New(map[string]string{versionkey.KeyPath: verOutputPath})
	info, err = svc.GetVersionInfo(headKey)
	if err != nil || info.GetVersion() != "2" {
		t.Fatalf("GetVersionInfo(head) = %v, %v", info, err)
	}

	stamp := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := svc.SaveVersionInfo(byVersion, version.Saved{Version: 1, Created: stamp}); err != nil {
		t.Fatalf("SaveVersionInfo: %v", err)
	}

	info, err = svc.GetVersionInfo(byVersion)
	if err != nil || !info.GetCreateTime().Equal(stamp) {
		t.Fatalf("created after SaveVersionInfo = %v, %v", info, err)
	}

	got, err := svc.Read(verOutputPath, 1)
	if err != nil || got != "one" {
		t.Fatalf("SaveVersionInfo changed content: %q, %v", got, err)
	}

	head, err := svc.Head(verOutputPath)
	if err != nil || head.Version != 2 {
		t.Fatalf("SaveVersionInfo changed head: %+v, %v", head, err)
	}
}

func TestVersionInfoInvalidKey(t *testing.T) {
	svc, _ := verMemory(t)
	verMustSave(t, svc, version.SaveParams{Path: verOutputPath, Content: "one", Step: "plan", Kind: "output"})

	cases := []struct {
		name string
		key  versionkey.Key
	}{
		{"nil key", nil},
		{"no path", verMustKey(t, "step[plan],v[1]")},
		{"empty path", verMustKey(t, "path[],v[1]")},
		{"bad version", verMustKey(t, "path[exec/flow_a/plan_output.md],v[x]")},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := svc.GetVersionInfo(tc.key); !errors.Is(err, versionkey.ErrInvalidKey) {
				t.Fatalf("GetVersionInfo err = %v, want ErrInvalidKey", err)
			}

			if err := svc.SaveVersionInfo(tc.key, version.Saved{Created: time.Now()}); !errors.Is(err, versionkey.ErrInvalidKey) {
				t.Fatalf("SaveVersionInfo err = %v, want ErrInvalidKey", err)
			}
		})
	}

	unknown := verMustKey(t, "path[missing.md],v[1]")
	if _, err := svc.GetVersionInfo(unknown); err == nil {
		t.Fatalf("GetVersionInfo of unknown path succeeded")
	}
}

func TestSaveWithStore(t *testing.T) {
	ctx := context.Background()
	d := verOnDisk(t, t.TempDir(), "flow_a")

	run, err := d.repo.CreateRun(ctx, "run_a")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}

	saved := verMustSave(t, d.svc, version.SaveParams{Path: verOutputPath, Content: "out", Step: "plan", Kind: "output", FlowRunID: run.ID, Meta: verMustKey(t, "by[test]")})

	row, err := d.repo.LatestFileVersion(ctx, verOutputPath)
	if err != nil {
		t.Fatalf("LatestFileVersion: %v", err)
	}
	if row.Version != int64(saved.Version) || row.RunContextID != d.rcID || row.StepID != "plan" || row.Kind != "output" {
		t.Fatalf("row = %+v", row)
	}
	if row.VersionKey != saved.Key.String() || row.Meta != "by[test]" || row.Checksum != saved.Checksum || row.SnapshotPath != saved.Snapshot {
		t.Fatalf("row = %+v, saved = %+v", row, saved)
	}

	refs, err := d.repo.Queries().ViewListStepRefs(ctx, run.ID)
	if err != nil {
		t.Fatalf("ViewListStepRefs: %v", err)
	}
	if len(refs) != 1 || refs[0].Role != "output" || refs[0].StepID != "plan" || refs[0].FileVersionID != row.ID {
		t.Fatalf("refs = %+v", refs)
	}

	again := verMustSave(t, d.svc, version.SaveParams{Path: verOutputPath, Content: "out2", Step: "plan", Kind: "output", FlowRunID: run.ID})
	refs, err = d.repo.Queries().ViewListStepRefs(ctx, run.ID)
	if err != nil || len(refs) != 1 || refs[0].Version != int64(again.Version) {
		t.Fatalf("refs after second save = %+v, %v", refs, err)
	}

	task := verMustSave(t, d.svc, version.SaveParams{Path: "exec/flow_a/implement/story_1_task_1_output.md", Content: "t", Step: "implement", Kind: "output", Role: "task_7_output", FlowRunID: run.ID})
	refs, err = d.repo.Queries().ViewListStepRefs(ctx, run.ID)
	if err != nil || len(refs) != 2 {
		t.Fatalf("refs after task save = %+v, %v", refs, err)
	}
	if refs[0].StepID != "implement" || refs[0].Role != "task_7_output" || refs[0].Version != int64(task.Version) {
		t.Fatalf("task ref = %+v", refs[0])
	}

	content, err := d.root.ReadFile(verOutputPath)
	if err != nil || content != "out2" {
		t.Fatalf("head file = %q, %v", content, err)
	}
}

func TestSaveWithStoreNoBinding(t *testing.T) {
	ctx := context.Background()
	d := verOnDisk(t, t.TempDir(), "flow_a")

	run, err := d.repo.CreateRun(ctx, "run_a")
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}

	verMustSave(t, d.svc, version.SaveParams{Path: verOutputPath, Content: "x", Step: "plan", Kind: "output"})
	verMustSave(t, d.svc, version.SaveParams{Path: runctx.FlowInputFile, Content: "x", Kind: "input", FlowRunID: run.ID})

	refs, err := d.repo.Queries().ViewListStepRefs(ctx, run.ID)
	if err != nil || len(refs) != 0 {
		t.Fatalf("refs = %+v, %v; want none", refs, err)
	}

	rows, err := d.repo.FileVersions(ctx, runctx.FlowInputFile)
	if err != nil || len(rows) != 1 {
		t.Fatalf("flow input rows = %+v, %v", rows, err)
	}
}

func TestFixtureReadWithoutDB(t *testing.T) {
	dir := testkit.RunContextDir(t)
	root, err := vfs.NewDisk(dir)
	if err != nil {
		t.Fatalf("NewDisk: %v", err)
	}

	svc, err := version.New(version.Params{Root: root})
	if err != nil {
		t.Fatalf("version.New: %v", err)
	}

	head, err := svc.Head(testkit.PlanDefPath)
	if err != nil || head.Version != testkit.CtxBasicPlanHead {
		t.Fatalf("Head = %+v, %v", head, err)
	}
	if head.Key.String() != "kind[def],step[plan],v[2]" || head.Meta.String() != "by[view],from[1]" {
		t.Fatalf("head key/meta = %q / %q", head.Key.String(), head.Meta.String())
	}
	if !head.Created.Equal(time.Date(2026, 12, 18, 10, 5, 0, 0, time.UTC)) {
		t.Fatalf("head created = %v", head.Created)
	}

	cases := []struct {
		version int
		want    string
	}{
		{0, testkit.PlanDefV2},
		{1, testkit.PlanDefV1},
		{2, testkit.PlanDefV2},
	}
	for _, tc := range cases {
		got, err := svc.Read(testkit.PlanDefPath, tc.version)
		if err != nil || strings.TrimSpace(got) != tc.want {
			t.Fatalf("Read(plan, %d) = %q, %v", tc.version, got, err)
		}
	}

	meta, err := svc.Meta()
	if err != nil || len(meta.Files) != testkit.CtxBasicFileCount || meta.Context != testkit.CtxBasic {
		t.Fatalf("Meta = %+v, %v", meta, err)
	}
}

func TestFixtureSaveContinuesNumbering(t *testing.T) {
	dir := testkit.RunContextDir(t)
	root, err := vfs.NewDisk(dir)
	if err != nil {
		t.Fatalf("NewDisk: %v", err)
	}

	svc, err := version.New(version.Params{Root: root, Context: "other", Kind: "other"})
	if err != nil {
		t.Fatalf("version.New: %v", err)
	}

	saved := verMustSave(t, svc, version.SaveParams{Path: testkit.PlanDefPath, Content: "# plan\n\nPlan v3.\n", Step: "plan", Kind: "def", Meta: verMustKey(t, "by[view],from[2]")})
	if saved.Version != 3 || saved.Snapshot != ".versions/prompts/2.plan/plan.md/v3.md" || saved.Key.String() != "kind[def],step[plan],v[3]" {
		t.Fatalf("saved = %+v", saved)
	}

	old, err := svc.Read(testkit.PlanDefPath, 1)
	if err != nil || strings.TrimSpace(old) != testkit.PlanDefV1 {
		t.Fatalf("v1 after save = %q, %v", old, err)
	}

	meta, err := svc.Meta()
	if err != nil {
		t.Fatalf("Meta: %v", err)
	}
	if meta.Context != testkit.CtxBasic || meta.Kind != testkit.CtxBasicKind {
		t.Fatalf("existing context/kind overwritten: %q/%q", meta.Context, meta.Kind)
	}
	if len(meta.Files) != testkit.CtxBasicFileCount {
		t.Fatalf("files = %d", len(meta.Files))
	}
}

func TestReconcile(t *testing.T) {
	ctx := context.Background()
	d := verOnDisk(t, testkit.RunContextDir(t), testkit.CtxBasic)

	if err := d.svc.Reconcile(); err != nil {
		t.Fatalf("Reconcile: %v", err)
	}

	rows, err := d.repo.FileVersions(ctx, testkit.PlanDefPath)
	if err != nil || len(rows) != 2 {
		t.Fatalf("plan rows = %+v, %v", rows, err)
	}
	if rows[0].Version != 2 || rows[0].VersionKey != "kind[def],step[plan],v[2]" || rows[0].Meta != "by[view],from[1]" || rows[0].SnapshotPath != ".versions/prompts/2.plan/plan.md/v2.md" || rows[0].StepID != "plan" || rows[0].Kind != "def" || rows[0].RunContextID != d.rcID {
		t.Fatalf("plan head row = %+v", rows[0])
	}

	meta, err := d.svc.Meta()
	if err != nil {
		t.Fatalf("Meta: %v", err)
	}
	for _, f := range meta.Files {
		latest, err := d.repo.LatestFileVersion(ctx, f.Path)
		if err != nil || latest.Version != int64(f.Head) {
			t.Fatalf("latest row of %s = %+v, %v; want head %d", f.Path, latest, err, f.Head)
		}
	}

	if err := d.svc.Reconcile(); err != nil {
		t.Fatalf("Reconcile again: %v", err)
	}

	rows, err = d.repo.FileVersions(ctx, testkit.PlanDefPath)
	if err != nil || len(rows) != 2 {
		t.Fatalf("Reconcile not idempotent: %d rows, %v", len(rows), err)
	}

	saved := verMustSave(t, d.svc, version.SaveParams{Path: testkit.PlanDefPath, Content: "v3", Step: "plan", Kind: "def"})
	row, err := d.repo.LatestFileVersion(ctx, testkit.PlanDefPath)
	if err != nil || row.Version != 3 || saved.Version != 3 {
		t.Fatalf("save after reconcile: row %+v, saved %d, %v", row, saved.Version, err)
	}
}

func TestSaveRowMatchesYAMLWithoutReconcile(t *testing.T) {
	ctx := context.Background()
	d := verOnDisk(t, testkit.RunContextDir(t), testkit.CtxBasic)

	saved := verMustSave(t, d.svc, version.SaveParams{Path: testkit.PlanDefPath, Content: "v3", Step: "plan", Kind: "def"})

	row, err := d.repo.LatestFileVersion(ctx, testkit.PlanDefPath)
	if err != nil {
		t.Fatalf("LatestFileVersion: %v", err)
	}

	if row.Version != int64(saved.Version) {
		t.Fatalf("db row version %d != yaml version %d (key %q)", row.Version, saved.Version, row.VersionKey)
	}
}
