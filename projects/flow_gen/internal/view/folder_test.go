package view_test

import (
	"strings"
	"testing"

	"github.com/siper92/akha/projects/flow_gen/internal/runctx"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
	"github.com/siper92/akha/projects/flow_gen/internal/testkit"
	"github.com/siper92/akha/projects/flow_gen/internal/view"
)

func folderFixture(t *testing.T) string {
	t.Helper()

	dir := testkit.RunContextDir(t)
	testkit.OpenRepo(t, dir)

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

	return view.FolderMarkdown(tree, meta)
}

func folderLines(md string) []string {
	return strings.Split(md, "\n")
}

func folderHasLine(lines []string, want string) bool {
	for _, l := range lines {
		if l == want {
			return true
		}
	}

	return false
}

func TestFolderMarkdownCtxBasic(t *testing.T) {
	md := folderFixture(t)
	lines := folderLines(md)

	if lines[0] != "# "+testkit.CtxBasic {
		t.Fatalf("first line = %q", lines[0])
	}

	headings := 0
	for _, l := range lines {
		if strings.HasPrefix(l, "# ") {
			headings++
		}
	}
	if headings != 1 {
		t.Fatalf("root headings = %d, want 1:\n%s", headings, md)
	}

	for _, want := range []string{
		"## exec",
		"## prompts",
		"### ctx_basic",
		"### 1.clarify",
		"### 2.plan",
		"- `plan.md` v2 (def)",
		"- `clarify.md` v1 (def)",
		"- `flow_input` v1 (input)",
		"- `clarify_input.md` v1 (input)",
		"- `clarify_output.md` v1 (output)",
		"- `tasks_output.json`",
	} {
		if !folderHasLine(lines, want) {
			t.Fatalf("folder markdown misses line %q:\n%s", want, md)
		}
	}

	for _, hidden := range []string{".versions", ".versioned.yaml", "gen.db", "v1.md"} {
		if strings.Contains(md, hidden) {
			t.Fatalf("folder markdown shows %q:\n%s", hidden, md)
		}
	}

	if strings.Index(md, "## exec") > strings.Index(md, "## prompts") {
		t.Fatalf("directories out of order:\n%s", md)
	}
	if strings.Index(md, "### 1.clarify") > strings.Index(md, "### 2.plan") {
		t.Fatalf("step dirs out of order:\n%s", md)
	}
}

func TestFolderMarkdownDepthCap(t *testing.T) {
	file := runctx.Node{Name: "deep.md", Path: "a/b/c/d/deep.md"}
	d := runctx.Node{Name: "d", Path: "a/b/c/d", Dir: true, Children: []runctx.Node{file}}
	c := runctx.Node{Name: "c", Path: "a/b/c", Dir: true, Children: []runctx.Node{d}}
	b := runctx.Node{Name: "b", Path: "a/b", Dir: true, Children: []runctx.Node{c}}
	a := runctx.Node{Name: "a", Path: "a", Dir: true, Children: []runctx.Node{b}}
	root := runctx.Node{Name: ".", Path: "", Dir: true, Children: []runctx.Node{a}}

	md := view.FolderMarkdown(root, runctx.Meta{Context: "deep"})

	if strings.Contains(md, "####") {
		t.Fatalf("heading deeper than ### :\n%s", md)
	}
	if !folderHasLine(folderLines(md), "- `deep.md`") {
		t.Fatalf("deep file missing:\n%s", md)
	}
	if !folderHasLine(folderLines(md), "## a") {
		t.Fatalf("first level dir missing:\n%s", md)
	}
}

func TestFolderMarkdownVersionedEntry(t *testing.T) {
	entry := runctx.FileEntry{Path: "x.md", Kind: "output", Head: 4}
	root := runctx.Node{Name: ".", Dir: true, Children: []runctx.Node{
		{Name: "x.md", Path: "x.md", Entry: &entry},
		{Name: "y.txt", Path: "y.txt"},
	}}

	md := view.FolderMarkdown(root, runctx.Meta{Context: "ctx"})
	lines := folderLines(md)

	if lines[0] != "# ctx" {
		t.Fatalf("root heading = %q", lines[0])
	}
	if !folderHasLine(lines, "- `x.md` v4 (output)") || !folderHasLine(lines, "- `y.txt`") {
		t.Fatalf("file lines:\n%s", md)
	}
}
