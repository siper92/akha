package runctx_test

import (
	"strings"
	"testing"
	"time"

	"github.com/siper92/akha/projects/flow_gen/internal/runctx"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
)

func metaTime(minute int) time.Time {
	return time.Date(2026, 12, 18, 10, minute, 0, 0, time.UTC)
}

func metaFixture() runctx.Meta {
	return runctx.Meta{
		Schema:  1,
		Context: "site_gen_2026_12_18_10_00_00",
		Kind:    "site",
		Files: []runctx.FileEntry{
			{
				Path: "exec/f/plan_output.md",
				Step: "plan",
				Kind: "output",
				Head: 1,
				Versions: []runctx.VersionEntry{
					{Version: 1, Key: "kind[output],step[plan],v[1]", Meta: "", Checksum: "c1", Snapshot: ".versions/exec/f/plan_output.md/v1.md", Created: metaTime(1)},
				},
			},
			{
				Path: "prompts/2.plan/plan.md",
				Step: "plan",
				Kind: "def",
				Head: 2,
				Versions: []runctx.VersionEntry{
					{Version: 1, Key: "kind[def],step[plan],v[1]", Meta: "by[init]", Checksum: "a1", Snapshot: ".versions/prompts/2.plan/plan.md/v1.md", Created: metaTime(0)},
					{Version: 2, Key: "kind[def],step[plan],v[2]", Meta: "by[view],from[1]", Checksum: "a2", Snapshot: ".versions/prompts/2.plan/plan.md/v2.md", Created: metaTime(5)},
				},
			},
		},
	}
}

func metaAssertEqual(t *testing.T, got runctx.Meta, want runctx.Meta) {
	t.Helper()

	if got.Schema != want.Schema || got.Context != want.Context || got.Kind != want.Kind {
		t.Fatalf("meta header = %d/%q/%q, want %d/%q/%q", got.Schema, got.Context, got.Kind, want.Schema, want.Context, want.Kind)
	}

	if len(got.Files) != len(want.Files) {
		t.Fatalf("files = %d, want %d", len(got.Files), len(want.Files))
	}

	for i := range want.Files {
		g, w := got.Files[i], want.Files[i]
		if g.Path != w.Path || g.Step != w.Step || g.Kind != w.Kind || g.Head != w.Head {
			t.Fatalf("file %d = %+v, want %+v", i, g, w)
		}

		if len(g.Versions) != len(w.Versions) {
			t.Fatalf("file %s versions = %d, want %d", w.Path, len(g.Versions), len(w.Versions))
		}

		for j := range w.Versions {
			gv, wv := g.Versions[j], w.Versions[j]
			if gv.Version != wv.Version || gv.Key != wv.Key || gv.Meta != wv.Meta || gv.Checksum != wv.Checksum || gv.Snapshot != wv.Snapshot || !gv.Created.Equal(wv.Created) {
				t.Fatalf("file %s version %d = %+v, want %+v", w.Path, j, gv, wv)
			}
		}
	}
}

func TestMetaRoundTrip(t *testing.T) {
	root := vfs.NewMemory[string]()
	want := metaFixture()

	if err := runctx.WriteMeta(root, want); err != nil {
		t.Fatalf("WriteMeta: %v", err)
	}

	raw, err := root.ReadFile(runctx.MetaFileName)
	if err != nil {
		t.Fatalf("read meta file: %v", err)
	}

	for _, part := range []string{"schema: 1", "context: site_gen_2026_12_18_10_00_00", "kind: site", "files:", "path: prompts/2.plan/plan.md", "head: 2", "versions:", "version: 2", "checksum: a2", "created: 2026-12-18T10:05:00Z"} {
		if !strings.Contains(raw, part) {
			t.Fatalf("meta yaml misses %q:\n%s", part, raw)
		}
	}

	got, err := runctx.ReadMeta(root)
	if err != nil {
		t.Fatalf("ReadMeta: %v", err)
	}

	metaAssertEqual(t, got, want)
	for _, f := range got.Files {
		for _, v := range f.Versions {
			if v.Created.Location() != time.UTC {
				t.Fatalf("created of %s v%d not UTC: %v", f.Path, v.Version, v.Created)
			}
		}
	}
}

func TestReadMetaMissingFile(t *testing.T) {
	got, err := runctx.ReadMeta(vfs.NewMemory[string]())
	if err != nil {
		t.Fatalf("ReadMeta: %v", err)
	}

	if got.Schema != 1 || got.Context != "" || got.Kind != "" || len(got.Files) != 0 {
		t.Fatalf("missing meta = %+v, want empty Meta{Schema:1}", got)
	}
}

func TestWriteMetaNormalizes(t *testing.T) {
	root := vfs.NewMemory[string]()
	in := runctx.Meta{
		Context: "c",
		Kind:    "site",
		Files: []runctx.FileEntry{
			{Path: "z.md", Head: 0, Versions: []runctx.VersionEntry{
				{Version: 3, Created: metaTime(3)},
				{Version: 1, Created: metaTime(1)},
				{Version: 2, Created: metaTime(2)},
			}},
			{Path: "a.md", Head: 9, Versions: []runctx.VersionEntry{{Version: 1, Created: metaTime(0)}}},
		},
	}

	if err := runctx.WriteMeta(root, in); err != nil {
		t.Fatalf("WriteMeta: %v", err)
	}

	got, err := runctx.ReadMeta(root)
	if err != nil {
		t.Fatalf("ReadMeta: %v", err)
	}

	if got.Schema != 1 {
		t.Fatalf("schema = %d, want 1", got.Schema)
	}

	if len(got.Files) != 2 || got.Files[0].Path != "a.md" || got.Files[1].Path != "z.md" {
		t.Fatalf("files not sorted by path: %+v", got.Files)
	}

	if got.Files[0].Head != 1 || got.Files[1].Head != 3 {
		t.Fatalf("heads = %d, %d; want 1, 3", got.Files[0].Head, got.Files[1].Head)
	}

	for i, v := range got.Files[1].Versions {
		if v.Version != i+1 {
			t.Fatalf("versions not ascending: %+v", got.Files[1].Versions)
		}
	}
}

func TestMetaUpsertSorted(t *testing.T) {
	var m runctx.Meta
	for _, p := range []string{"prompts/2.plan/plan.md", "exec/flow_input", "prompts/1.clarify/clarify.md"} {
		m.Upsert(runctx.FileEntry{Path: p, Kind: "def", Head: 1})
	}

	want := []string{"exec/flow_input", "prompts/1.clarify/clarify.md", "prompts/2.plan/plan.md"}
	if len(m.Files) != len(want) {
		t.Fatalf("files = %d, want %d", len(m.Files), len(want))
	}
	for i, p := range want {
		if m.Files[i].Path != p {
			t.Fatalf("file %d = %q, want %q", i, m.Files[i].Path, p)
		}
	}

	m.Upsert(runctx.FileEntry{Path: "prompts/1.clarify/clarify.md", Step: "clarify", Kind: "def", Head: 2})
	if len(m.Files) != 3 {
		t.Fatalf("upsert of existing path added a file: %d", len(m.Files))
	}

	e, ok := m.Entry("prompts/1.clarify/clarify.md")
	if !ok || e.Head != 2 || e.Step != "clarify" {
		t.Fatalf("Entry after replace = %+v, %v", e, ok)
	}

	if _, ok := m.Entry("missing.md"); ok {
		t.Fatalf("Entry(missing) found")
	}
}

func TestMetaFind(t *testing.T) {
	var m runctx.Meta
	m.Upsert(runctx.FileEntry{Path: "exec/f/plan_output_b.md", Step: "plan", Kind: "output"})
	m.Upsert(runctx.FileEntry{Path: "exec/f/plan_output_a.md", Step: "plan", Kind: "output"})
	m.Upsert(runctx.FileEntry{Path: "prompts/2.plan/plan.md", Step: "plan", Kind: "def"})

	cases := []struct {
		step string
		kind string
		path string
		ok   bool
	}{
		{"plan", "output", "exec/f/plan_output_a.md", true},
		{"plan", "def", "prompts/2.plan/plan.md", true},
		{"plan", "input", "", false},
		{"clarify", "def", "", false},
	}

	for _, tc := range cases {
		e, ok := m.Find(tc.step, tc.kind)
		if ok != tc.ok || e.Path != tc.path {
			t.Fatalf("Find(%q, %q) = %q, %v; want %q, %v", tc.step, tc.kind, e.Path, ok, tc.path, tc.ok)
		}
	}
}
