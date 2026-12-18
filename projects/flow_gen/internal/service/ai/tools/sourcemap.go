package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/siper92/akha/projects/flow_gen/internal/service/ai"
	"github.com/siper92/akha/projects/flow_gen/internal/service/sourcemap"
)

const (
	moduleLinePrefix = "module: "
	fileLinePrefix   = "file: "
)

type sourceMapInput struct {
	PathPrefix string `json:"path_prefix"`
}

func SourceMap(svc sourcemap.Service) []ai.Tool {
	return []ai.Tool{
		ai.NewTool(
			"source_map_get",
			"Get the source map of the project: files with imports, types and function signatures. Optionally only the files whose path starts with path_prefix.",
			ai.Schema{Properties: map[string]any{
				"path_prefix": stringType("only files whose path starts with this prefix, empty for all files"),
			}},
			func(_ context.Context, in sourceMapInput) (string, error) {
				sm, err := svc.GetSourceMap()
				if err != nil {
					return "", fmt.Errorf("source map: %w", err)
				}

				return filterBlocks(sm.Text, in.PathPrefix), nil
			},
		),
	}
}

func filterBlocks(text string, prefix string) string {
	if prefix == "" {
		return text
	}

	var blocks []string
	var cur []string
	flush := func() {
		if len(cur) > 0 {
			blocks = append(blocks, strings.Join(cur, "\n"))
		}
		cur = nil
	}

	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, moduleLinePrefix) {
			flush()
		}
		cur = append(cur, line)
	}
	flush()

	var out []string
	for _, b := range blocks {
		if strings.HasPrefix(blockPath(b), prefix) {
			out = append(out, b)
		}
	}

	return strings.Join(out, "\n")
}

func blockPath(block string) string {
	for _, line := range strings.Split(block, "\n") {
		if rest, ok := strings.CutPrefix(line, fileLinePrefix); ok {
			return strings.TrimSpace(rest)
		}
	}

	return ""
}
