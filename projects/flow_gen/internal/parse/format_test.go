package parse

import (
	"strings"
	"testing"
)

func formatDoc(lines ...string) string {
	return "# @id: step\n# @answers\n## @format\n" + strings.Join(lines, "\n") + "\n"
}

type formatCase struct {
	name string
	doc  string
	want Format
	ok   bool
}

func runFormatCases(t *testing.T, cases []formatCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			step, err := Parse(c.doc)
			if err != nil {
				t.Fatal(err)
			}
			got, ok := ParseFormat(step)
			if ok != c.ok || got != c.want {
				t.Errorf("got %+v, %v, want %+v, %v", got, ok, c.want, c.ok)
			}
		})
	}
}

// --- missing format

func TestParseFormatNilStep(t *testing.T) {
	got, ok := ParseFormat(nil)
	if ok || got != (Format{}) {
		t.Errorf("got %+v, %v", got, ok)
	}
}

func TestParseFormatMissing(t *testing.T) {
	runFormatCases(t, []formatCase{
		{
			name: "no_answers_section",
			doc:  "# @id: step\n# @idea\n## @format\njson\n",
		},
		{
			name: "no_format_subsection",
			doc:  "# @id: step\n# @answers\nsome text\n## other\njson\n",
		},
		{
			name: "empty_format",
			doc:  formatDoc("", "  ", ""),
		},
	})
}

// --- plain format

func TestParseFormatPlain(t *testing.T) {
	runFormatCases(t, []formatCase{
		{
			name: "bare_kind_word",
			doc:  formatDoc("json"),
			want: Format{Kind: "json"},
			ok:   true,
		},
		{
			name: "bare_kind_word_blank_lines",
			doc:  formatDoc("", "  json  ", ""),
			want: Format{Kind: "json"},
			ok:   true,
		},
		{
			name: "multi_line_text",
			doc:  formatDoc("first line", "", "second line"),
			want: Format{Kind: DEFAULT_FORMAT_KIND, Body: "first line\n\nsecond line"},
			ok:   true,
		},
		{
			name: "next_subsection_excluded",
			doc:  formatDoc("json", "## other", "more text"),
			want: Format{Kind: "json"},
			ok:   true,
		},
		{
			name: "next_section_excluded",
			doc:  formatDoc("json", "# @rate", "more text"),
			want: Format{Kind: "json"},
			ok:   true,
		},
	})
}

// --- fenced format

func TestParseFormatFenced(t *testing.T) {
	runFormatCases(t, []formatCase{
		{
			name: "kind_and_body",
			doc:  formatDoc("```json", "{", `  "a": 1`, "}", "```"),
			want: Format{Kind: "json", Body: "{\n  \"a\": 1\n}"},
			ok:   true,
		},
		{
			name: "no_kind",
			doc:  formatDoc("```", "a b", "```"),
			want: Format{Kind: DEFAULT_FORMAT_KIND, Body: "a b"},
			ok:   true,
		},
		{
			name: "empty_body",
			doc:  formatDoc("````json", "", "````"),
			want: Format{Kind: "json"},
			ok:   true,
		},
		{
			name: "no_body_lines",
			doc:  formatDoc("```json", "```"),
			want: Format{Kind: "json"},
			ok:   true,
		},
		{
			name: "blank_edges_trimmed",
			doc:  formatDoc("```", "", "a", "", "b", "", "```"),
			want: Format{Kind: DEFAULT_FORMAT_KIND, Body: "a\n\nb"},
			ok:   true,
		},
		{
			name: "unclosed_fence",
			doc:  formatDoc("```md", "a", "b"),
			want: Format{Kind: "md", Body: "a\nb"},
			ok:   true,
		},
		{
			name: "nested_fence_in_longer_fence",
			doc:  formatDoc("````md", "```go", "x", "```", "````"),
			want: Format{Kind: "md", Body: "```go\nx\n```"},
			ok:   true,
		},
		{
			name: "text_around_fence",
			doc:  formatDoc("before text", "```md", "a", "```", "after text"),
			want: Format{Kind: "md", Body: "a"},
			ok:   true,
		},
		{
			name: "first_fence_is_used",
			doc:  formatDoc("```md", "a", "```", "```go", "b", "```"),
			want: Format{Kind: "md", Body: "a"},
			ok:   true,
		},
		{
			name: "headers_inside_fence",
			doc:  formatDoc("```", "# @story", "## @task_list", "### task", "```", "# @rate", "x"),
			want: Format{Kind: DEFAULT_FORMAT_KIND, Body: "# @story\n## @task_list\n### task"},
			ok:   true,
		},
	})
}

// --- fence kind

func TestFenceKind(t *testing.T) {
	cases := []struct {
		name string
		line string
		want string
	}{
		{
			name: "no_info",
			line: "```",
			want: DEFAULT_FORMAT_KIND,
		},
		{
			name: "kind",
			line: "```json",
			want: "json",
		},
		{
			name: "kind_after_space",
			line: "``` yaml",
			want: "yaml",
		},
		{
			name: "first_word_is_used",
			line: "```go main.go",
			want: "go",
		},
		{
			name: "indented_longer_fence",
			line: "  ````md  ",
			want: "md",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := fenceKind(c.line); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

// --- fence state

func TestFenceNext(t *testing.T) {
	cases := []struct {
		name  string
		lines []string
		want  int
	}{
		{
			name:  "plain_line",
			lines: []string{"text"},
			want:  0,
		},
		{
			name:  "too_short",
			lines: []string{"``"},
			want:  0,
		},
		{
			name:  "opens",
			lines: []string{"```"},
			want:  3,
		},
		{
			name:  "opens_with_info",
			lines: []string{"````json"},
			want:  4,
		},
		{
			name:  "opens_indented",
			lines: []string{"  ```"},
			want:  3,
		},
		{
			name:  "inline_code_does_not_open",
			lines: []string{"```code```"},
			want:  0,
		},
		{
			name:  "same_size_closes",
			lines: []string{"```go", "x", "```"},
			want:  0,
		},
		{
			name:  "longer_closes",
			lines: []string{"```", "`````"},
			want:  0,
		},
		{
			name:  "shorter_does_not_close",
			lines: []string{"````", "```"},
			want:  4,
		},
		{
			name:  "info_does_not_close",
			lines: []string{"```", "```go"},
			want:  3,
		},
		{
			name:  "reopens",
			lines: []string{"```", "```", "````"},
			want:  4,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var f fence
			for _, line := range c.lines {
				f.next(line)
			}
			if f.size != c.want || f.open() != (c.want > 0) {
				t.Errorf("size = %d, open = %v, want %d", f.size, f.open(), c.want)
			}
		})
	}
}
