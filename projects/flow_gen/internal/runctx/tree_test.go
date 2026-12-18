package runctx_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/siper92/akha/projects/flow_gen/internal/runctx"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
	"github.com/siper92/akha/projects/flow_gen/internal/testkit"
)

func treeLoad(t *testing.T, dir string) (runctx.Node, runctx.Meta) {
	t.Helper()

	root, err := vfs.NewDisk(dir)
	if err != nil {
		t.Fatalf("NewDisk: %v", err)
	}

	meta, err := runctx.ReadMeta(root)
	if err != nil {
		t.Fatalf("ReadMeta: %v", err)
	}

	tree, err := runctx.ReadTree(root, meta)
	if err != nil {
		t.Fatalf("ReadTree: %v", err)
	}

	return tree, meta
}

func treeChild(t *testing.T, n runctx.Node, name string) runctx.Node {
	t.Helper()

	for _, c := range n.Children {
		if c.Name == name {
			return c
		}
	}

	t.Fatalf("node %q has no child %q", n.Path, name)

	return runctx.Node{}
}

func treeNames(n runctx.Node) []string {
	out := make([]string, 0, len(n.Children))
	for _, c := range n.Children {
		out = append(out, c.Name)
	}

	return out
}

func treeEqualNames(t *testing.T, n runctx.Node, want []string) {
	t.Helper()

	got := treeNames(n)
	if len(got) != len(want) {
		t.Fatalf("children of %q = %q, want %q", n.Path, got, want)
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("children of %q = %q, want %q", n.Path, got, want)
		}
	}
}

func TestReadMetaFixture(t *testing.T) {
	_, meta := treeLoad(t, testkit.RunContextDir(t))

	if meta.Context != testkit.CtxBasic || meta.Kind != testkit.CtxBasicKind || meta.Schema != 1 {
		t.Fatalf("meta header = %+v", meta)
	}

	if len(meta.Files) != testkit.CtxBasicFileCount {
		t.Fatalf("files = %d, want %d", len(meta.Files), testkit.CtxBasicFileCount)
	}

	plan, ok := meta.Entry(testkit.PlanDefPath)
	if !ok || plan.Head != testkit.CtxBasicPlanHead || len(plan.Versions) != 2 || plan.Step != "plan" || plan.Kind != "def" {
		t.Fatalf("plan entry = %+v, %v", plan, ok)
	}

	if e, ok := meta.Find("clarify", "output"); !ok || e.Path != testkit.ClarifyOutputPath {
		t.Fatalf("Find(clarify, output) = %+v, %v", e, ok)
	}
}

func TestReadTreeContext(t *testing.T) {
	dir := testkit.RunContextDir(t)
	if err := os.WriteFile(filepath.Join(dir, runctx.DBFile), []byte("x"), 0o644); err != nil {
		t.Fatalf("write db: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, runctx.DBFile+"-journal"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write journal: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, runctx.MetricsFile), []byte("{}\n"), 0o644); err != nil {
		t.Fatalf("write metrics: %v", err)
	}

	tree, _ := treeLoad(t, dir)

	if tree.Name != "." || tree.Path != "" || !tree.Dir {
		t.Fatalf("root node = %+v", tree)
	}

	treeEqualNames(t, tree, []string{"exec", "prompts", runctx.MetricsFile})

	exec := treeChild(t, tree, "exec")
	if !exec.Dir || exec.Path != "exec" {
		t.Fatalf("exec node = %+v", exec)
	}
	treeEqualNames(t, exec, []string{"ctx_basic", "flow_input"})

	flowDir := treeChild(t, exec, "ctx_basic")
	if flowDir.Path != "exec/ctx_basic" {
		t.Fatalf("flow dir path = %q", flowDir.Path)
	}
	treeEqualNames(t, flowDir, []string{"clarify_input.md", "clarify_output.md", "tasks_output.json"})

	prompts := treeChild(t, tree, "prompts")
	treeEqualNames(t, prompts, []string{"1.clarify", "2.plan"})
	treeEqualNames(t, treeChild(t, prompts, "2.plan"), []string{"plan.md"})

	metrics := treeChild(t, tree, runctx.MetricsFile)
	if metrics.Dir || metrics.Entry != nil {
		t.Fatalf("metrics node = %+v", metrics)
	}
}

func TestReadTreeEntries(t *testing.T) {
	tree, _ := treeLoad(t, testkit.RunContextDir(t))

	cases := []struct {
		path      []string
		versioned bool
		head      int
		kind      string
	}{
		{[]string{"prompts", "2.plan", "plan.md"}, true, 2, "def"},
		{[]string{"prompts", "1.clarify", "clarify.md"}, true, 1, "def"},
		{[]string{"exec", "flow_input"}, true, 1, "input"},
		{[]string{"exec", "ctx_basic", "clarify_output.md"}, true, 1, "output"},
		{[]string{"exec", "ctx_basic", "tasks_output.json"}, false, 0, ""},
	}

	for _, tc := range cases {
		n := tree
		for _, name := range tc.path {
			n = treeChild(t, n, name)
		}

		if n.Dir {
			t.Fatalf("%s is a dir", n.Path)
		}

		if !tc.versioned {
			if n.Entry != nil {
				t.Fatalf("%s has entry %+v", n.Path, n.Entry)
			}
			continue
		}

		if n.Entry == nil {
			t.Fatalf("%s has no entry", n.Path)
		}

		if n.Entry.Path != n.Path || n.Entry.Head != tc.head || n.Entry.Kind != tc.kind {
			t.Fatalf("%s entry = %+v", n.Path, n.Entry)
		}
	}
}

func TestReadTreeMemory(t *testing.T) {
	root := vfs.NewMemory[string]()
	for _, p := range []string{"b.md", "a.md", "zdir/x.md", "adir/y.md", ".versions/a.md/v1.md", ".versioned.yaml", "gen.db"} {
		if err := treeWriteMem(root, p); err != nil {
			t.Fatalf("write %s: %v", p, err)
		}
	}

	var meta runctx.Meta
	meta.Upsert(runctx.FileEntry{Path: "a.md", Kind: "def", Head: 1})

	tree, err := runctx.ReadTree(root, meta)
	if err != nil {
		t.Fatalf("ReadTree: %v", err)
	}

	treeEqualNames(t, tree, []string{"adir", "zdir", "a.md", "b.md"})

	if a := treeChild(t, tree, "a.md"); a.Entry == nil || a.Entry.Head != 1 {
		t.Fatalf("a.md entry = %+v", a.Entry)
	}

	if y := treeChild(t, treeChild(t, tree, "adir"), "y.md"); y.Path != "adir/y.md" {
		t.Fatalf("y.md path = %q", y.Path)
	}
}

func treeWriteMem(root vfs.FSService, name string) error {
	parts := strings.Split(name, "/")
	for i := 1; i < len(parts); i++ {
		dir := strings.Join(parts[:i], "/")
		exists, err := root.Exists(dir)
		if err != nil {
			return err
		}
		if !exists {
			if err := root.CreateDir(dir); err != nil {
				return err
			}
		}
	}

	return root.WriteFile(name, "x")
}
