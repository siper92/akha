package tools_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/siper92/akha/projects/flow_gen/internal/service/ai/tools"
	"github.com/siper92/akha/projects/flow_gen/internal/service/sourcemap"
)

const smToolText = `module: example.com/m
file: internal/a/a.go
imports:
types:
exports:
  - func A()
private:

---
module: example.com/m
file: internal/b/b.go
imports:
types:
exports:
  - func B()
private:

---
module: example.com/m
file: cmd/main.go
imports:
types:
exports:
private:
  - func main()
`

var errSmTool = errors.New("source map down")

type smToolFake struct {
	text string
	err  error
}

func (f smToolFake) GenerateSourceMap() (sourcemap.SourceMap, error) {
	return sourcemap.SourceMap{Text: f.text}, f.err
}

func (f smToolFake) GetSourceMap() (sourcemap.SourceMap, error) {
	return sourcemap.SourceMap{Text: f.text}, f.err
}

func TestSourceMapToolDefinition(t *testing.T) {
	list := tools.SourceMap(smToolFake{text: smToolText})
	if len(list) != 1 {
		t.Fatalf("tools = %d, want 1", len(list))
	}

	tool := list[0]
	if tool.Name() != "source_map_get" {
		t.Fatalf("name = %q", tool.Name())
	}
	if tool.Description() == "" {
		t.Fatalf("empty description")
	}
	if _, ok := tool.Schema().Properties["path_prefix"]; !ok {
		t.Fatalf("schema = %+v", tool.Schema())
	}
}

func TestSourceMapToolCall(t *testing.T) {
	tool := tools.SourceMap(smToolFake{text: smToolText})[0]

	cases := []struct {
		name    string
		input   string
		has     []string
		hasNot  []string
		wantAll bool
	}{
		{"no input", `{}`, []string{"file: internal/a/a.go", "file: internal/b/b.go", "file: cmd/main.go"}, nil, true},
		{"empty prefix", `{"path_prefix":""}`, nil, nil, true},
		{"internal", `{"path_prefix":"internal/"}`, []string{"file: internal/a/a.go", "file: internal/b/b.go"}, []string{"file: cmd/main.go"}, false},
		{"one file", `{"path_prefix":"internal/b"}`, []string{"file: internal/b/b.go", "func B()"}, []string{"file: internal/a/a.go", "func A()", "file: cmd/main.go"}, false},
		{"no match", `{"path_prefix":"nothing/"}`, nil, []string{"file:"}, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, err := tool.Call(context.Background(), json.RawMessage(tc.input))
			if err != nil {
				t.Fatalf("Call: %v", err)
			}

			if tc.wantAll && out != smToolText {
				t.Fatalf("Call without prefix must return the whole text, got:\n%s", out)
			}

			for _, s := range tc.has {
				if !strings.Contains(out, s) {
					t.Fatalf("output misses %q:\n%s", s, out)
				}
			}

			for _, s := range tc.hasNot {
				if strings.Contains(out, s) {
					t.Fatalf("output contains %q:\n%s", s, out)
				}
			}
		})
	}
}

func TestSourceMapToolError(t *testing.T) {
	tool := tools.SourceMap(smToolFake{err: errSmTool})[0]

	_, err := tool.Call(context.Background(), json.RawMessage(`{}`))
	if err == nil || !strings.Contains(err.Error(), errSmTool.Error()) {
		t.Fatalf("Call err = %v, want service error", err)
	}
}
