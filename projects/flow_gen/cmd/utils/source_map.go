package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/siper92/akha/projects/flow_gen/internal/service/sourcemap"
	"github.com/siper92/akha/projects/flow_gen/internal/utils"
)

type sourceMapFlags struct {
	path        string
	output      string
	withPrivate bool
}

func (f *sourceMapFlags) bind(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.path, "path", "", "directory to parse recursively")
	cmd.Flags().StringVar(&f.output, "output", "", "directory for the source map file")
	cmd.Flags().BoolVar(&f.withPrivate, "with-private", false, "include private funcs and types")
	utils.StopOnError(cmd.MarkFlagRequired("path"))
	utils.StopOnError(cmd.MarkFlagRequired("output"))
}

func newSourceMapCmd() *cobra.Command {
	var flags sourceMapFlags
	cmd := &cobra.Command{
		Use:   "source-map",
		Short: "Write a source map of a go module",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			utils.StopOnError(runSourceMap(cmd.Context(), flags))
		},
	}
	flags.bind(cmd)

	return cmd
}

func runSourceMap(ctx context.Context, flags sourceMapFlags) error {
	abs := utils.StopRun(filepath.Abs(flags.path))
	files := utils.StopRun(sourcemap.NewParser().Parse(ctx, abs, sourcemap.Options{WithPrivate: flags.withPrivate}))
	data := utils.StopRun(sourcemap.NewEncoder().Encode(ctx, files))

	return writeSourceMapFile(flags.output, filepath.Base(abs), data)
}

func writeSourceMapFile(output string, packageName string, data []byte) error {
	if err := os.MkdirAll(output, 0o755); err != nil {
		return fmt.Errorf("create source map dir %s: %w", output, err)
	}

	name := fmt.Sprintf("source_map_%s_%s.goyml", packageName, time.Now().Format("20060102_150405"))
	latestSourceMapName := fmt.Sprintf("source_map_%s_latest.goyml", packageName)
	target := filepath.Join(output, name)
	if err := os.WriteFile(target, data, 0o644); err != nil {
		return fmt.Errorf("write source map %s: %w", target, err)
	}

	latestSourceMap := filepath.Join(output, latestSourceMapName)
	if err := os.WriteFile(latestSourceMap, data, 0o644); err != nil {
		return fmt.Errorf("write source map %s: %w", latestSourceMap, err)
	}

	fmt.Println(target)

	return nil
}
