package main

import (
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

func newSourceMapCmd() *cobra.Command {
	var flags sourceMapFlags
	cmd := &cobra.Command{
		Use:   "source-map",
		Short: "Write a source map of a go module",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			ctx := cmd.Context()
			abs := utils.StopRun(filepath.Abs(flags.path))
			sourceFiles := utils.StopRun(sourcemap.NewParser().Parse(ctx, abs, sourcemap.Options{WithPrivate: flags.withPrivate}))
			resultMap := utils.StopRun(sourcemap.NewEncoder().Encode(ctx, sourceFiles))

			packageName := filepath.Base(abs)
			sourMapPath := filepath.Join(flags.output, getMapName(packageName))
			latestSourceMapPath := filepath.Join(flags.output, getLatestSourceMapName(packageName))

			utils.StopOnError(os.MkdirAll(flags.output, 0o755))
			utils.StopOnError(os.WriteFile(sourMapPath, resultMap, 0o644))
			utils.StopOnError(os.WriteFile(latestSourceMapPath, resultMap, 0o644))
		},
	}
	flags.bind(cmd)

	return cmd
}

func (f *sourceMapFlags) bind(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.path, "path", "", "directory to parse recursively")
	cmd.Flags().StringVar(&f.output, "output", "", "directory for the source map file")
	cmd.Flags().BoolVar(&f.withPrivate, "with-private", false, "include private funcs and types")
	utils.StopOnError(cmd.MarkFlagRequired("path"))
	utils.StopOnError(cmd.MarkFlagRequired("output"))
}

func getMapName(packageName string) string {
	return fmt.Sprintf("source_map_%s_%s.goyml", packageName, time.Now().Format("20060102_150405"))
}

func getLatestSourceMapName(packageName string) string {
	return fmt.Sprintf("source_map_%s_latest.goyml", packageName)
}
