package tools

import (
	"context"
	"strings"

	"github.com/siper92/akha/projects/flow_gen/internal/service/ai"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
)

type writeFileInput struct {
	FileName string `json:"fileName"`
	Content  string `json:"content"`
}

type fileInput struct {
	FileName string `json:"fileName"`
}

type dirInput struct {
	DirName string `json:"dirName"`
}

func Files(fs vfs.FSService) []ai.Tool {
	return []ai.Tool{
		ai.NewTool(
			"readFile",
			"Read a text file and return its content.",
			fileSchema(),
			func(ctx context.Context, in fileInput) (string, error) {
				return fs.ReadFile(ctx, in.FileName)
			},
		),
		ai.NewTool(
			"writeFile",
			"Create or overwrite a text file with the given content. Missing parent directories are created.",
			ai.Schema{
				Properties: map[string]any{
					"fileName": stringType("File path relative to the root directory."),
					"content":  stringType("The full content of the file."),
				},
				Required: []string{"fileName", "content"},
			},
			func(ctx context.Context, in writeFileInput) (string, error) {
				return "written " + in.FileName, fs.WriteFile(ctx, in.FileName, in.Content)
			},
		),
		ai.NewTool(
			"readDir",
			"List the entries of a directory, one per line, directories end with a slash.",
			dirSchema("Directory path relative to the root directory, use . for the root directory."),
			func(ctx context.Context, in dirInput) (string, error) {
				entries, err := fs.ReadDir(ctx, in.DirName)
				if err != nil {
					return "", err
				}
				return listing(entries), nil
			},
		),
		ai.NewTool(
			"createDir",
			"Create a directory with its missing parents.",
			dirSchema("Directory path relative to the root directory."),
			func(ctx context.Context, in dirInput) (string, error) {
				return "created " + in.DirName, fs.CreateDir(ctx, in.DirName)
			},
		),
		ai.NewTool(
			"deleteFile",
			"Delete a file.",
			fileSchema(),
			func(ctx context.Context, in fileInput) (string, error) {
				return "deleted " + in.FileName, fs.DeleteFile(ctx, in.FileName)
			},
		),
		ai.NewTool(
			"deleteDir",
			"Delete a directory with everything in it. The root directory can't be deleted.",
			dirSchema("Directory path relative to the root directory."),
			func(ctx context.Context, in dirInput) (string, error) {
				return "deleted " + in.DirName, fs.DeleteDir(ctx, in.DirName)
			},
		),
	}
}

func stringType(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

func fileSchema() ai.Schema {
	return ai.Schema{
		Properties: map[string]any{"fileName": stringType("File path relative to the root directory.")},
		Required:   []string{"fileName"},
	}
}

func dirSchema(description string) ai.Schema {
	return ai.Schema{
		Properties: map[string]any{"dirName": stringType(description)},
		Required:   []string{"dirName"},
	}
}

func listing(entries []vfs.Entry) string {
	if len(entries) == 0 {
		return "empty directory"
	}

	lines := make([]string, 0, len(entries))
	for _, entry := range entries {
		line := entry.Name
		if entry.Dir {
			line += "/"
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}
