package section_test

import (
	"strings"
	"testing"

	"github.com/siper92/akha/projects/flow_gen/internal/view/section"
)

const secDoc = "# Title\n" +
	"intro\n" +
	"## Setup\n" +
	"setup body\n" +
	"### Details\n" +
	"detail body\n" +
	"## Setup\n" +
	"second setup\n" +
	"```md\n" +
	"# not a heading\n" +
	"## also not\n" +
	"```\n" +
	"## Last Part!\n" +
	"end\n"

func secSlugs(secs []*section.Section) []string {
	out := []string{}
	for _, s := range secs {
		out = append(out, s.Slug)
	}

	return out
}

func secEqual(t *testing.T, got []string, want []string) {
	t.Helper()

	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestParseNesting(t *testing.T) {
	roots := section.Parse(secDoc)
	if len(roots) != 1 {
		t.Fatalf("roots = %d, want 1", len(roots))
	}

	root := roots[0]
	if root.Level != 1 || root.Title != "Title" || root.Slug != "title" || root.Line != 1 {
		t.Fatalf("root = %+v", root)
	}
	if strings.TrimSpace(root.Body) != "intro" {
		t.Fatalf("root body = %q", root.Body)
	}

	secEqual(t, secSlugs(root.Children), []string{"setup", "setup-1", "last-part"})

	first := root.Children[0]
	if first.Level != 2 || len(first.Children) != 1 || first.Children[0].Title != "Details" || first.Children[0].Level != 3 {
		t.Fatalf("first setup = %+v", first)
	}
	if len(root.Children[1].Children) != 0 {
		t.Fatalf("fenced headings became sections: %+v", root.Children[1].Children)
	}
}

func TestParseCodeFenceIgnored(t *testing.T) {
	flat := section.Flatten(section.Parse(secDoc))
	for _, s := range flat {
		if strings.Contains(s.Title, "not") {
			t.Fatalf("heading inside code fence parsed: %+v", s)
		}
	}

	dup, ok := section.Find(section.Parse(secDoc), "setup-1")
	if !ok {
		t.Fatalf("Find(setup-1) failed")
	}
	if !strings.Contains(dup.Body, "second setup") || !strings.Contains(dup.Body, "# not a heading") {
		t.Fatalf("duplicate section body = %q", dup.Body)
	}
}

func TestFlattenOrder(t *testing.T) {
	flat := section.Flatten(section.Parse(secDoc))
	secEqual(t, secSlugs(flat), []string{"title", "setup", "details", "setup-1", "last-part"})

	if len(section.Flatten(nil)) != 0 {
		t.Fatalf("Flatten(nil) not empty")
	}
}

func TestFind(t *testing.T) {
	roots := section.Parse(secDoc)

	cases := []struct {
		slug  string
		title string
		ok    bool
	}{
		{"title", "Title", true},
		{"details", "Details", true},
		{"setup", "Setup", true},
		{"last-part", "Last Part!", true},
		{"missing", "", false},
	}

	for _, tc := range cases {
		s, ok := section.Find(roots, tc.slug)
		if ok != tc.ok {
			t.Fatalf("Find(%q) ok = %v", tc.slug, ok)
		}
		if ok && s.Title != tc.title {
			t.Fatalf("Find(%q) = %q, want %q", tc.slug, s.Title, tc.title)
		}
	}
}

func TestParseLevelSkips(t *testing.T) {
	roots := section.Parse("# A\n### C\n## B\n# D\n")
	if len(roots) != 2 {
		t.Fatalf("roots = %d, want 2", len(roots))
	}

	secEqual(t, secSlugs(roots[0].Children), []string{"c", "b"})
	if roots[1].Title != "D" {
		t.Fatalf("second root = %+v", roots[1])
	}
}

func TestParseNoHeadings(t *testing.T) {
	if got := section.Parse("just text\nmore text\n"); len(got) != 0 {
		t.Fatalf("sections = %+v", got)
	}
	if got := section.Parse(""); len(got) != 0 {
		t.Fatalf("sections of empty doc = %+v", got)
	}
}

func TestSlug(t *testing.T) {
	cases := map[string]string{
		"Hello World":     "hello-world",
		"  Trim  me  ":    "trim-me",
		"API v2: Details": "api-v2-details",
	}

	for in, want := range cases {
		if got := section.Slug(in); got != want {
			t.Fatalf("Slug(%q) = %q, want %q", in, got, want)
		}
	}
}
