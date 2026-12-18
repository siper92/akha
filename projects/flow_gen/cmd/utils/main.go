package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/siper92/akha/projects/flow_gen/internal/utils"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/siper92/akha/projects/flow_gen/internal/service/sourcemap"
)

const (
	flagPath        = "path"
	flagOutput      = "output"
	flagWithPrivate = "with-private"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := newRootCmd().ExecuteContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		stop()
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "akha_utils",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(newSourceMapCmd())

	return root
}

func newSourceMapCmd() *cobra.Command {
	v := viper.New()
	cmd := &cobra.Command{
		Use:   "source-map",
		Short: "write a source map of a go module",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runSourceMap(
				cmd.Context(),
				v.GetString(flagPath),
				v.GetString(flagOutput),
				v.GetBool(flagWithPrivate),
			)
		},
	}
	cmd.Flags().String(flagPath, "", "directory to parse recursively")
	cmd.Flags().String(flagOutput, "", "directory for the source map file")
	cmd.Flags().Bool(flagWithPrivate, false, "include private funcs and types")
	_ = cmd.MarkFlagRequired(flagPath)
	_ = cmd.MarkFlagRequired(flagOutput)
	_ = v.BindPFlags(cmd.Flags())

	return cmd
}

func runSourceMap(ctx context.Context, path string, output string, withPrivate bool) error {
	abs := utils.StopRun(filepath.Abs(path))
	files := utils.StopRun(sourcemap.NewParser().Parse(ctx, abs, sourcemap.Options{WithPrivate: withPrivate}))
	data := utils.StopRun(sourcemap.NewEncoder().Encode(ctx, files))

	return writeSourceMapFile(output, filepath.Base(abs), data)
}

func writeSourceMapFile(output string, packageName string, data []byte) error {
	if err := os.MkdirAll(output, 0o755); err != nil {
		return err
	}

	name := fmt.Sprintf("source_map_%s_%s.goyml", packageName, time.Now().Format("20060102_150405"))
	latestSourceMapName := fmt.Sprintf("source_map_%s_latest.goyml", packageName)
	target := filepath.Join(output, name)
	if err := os.WriteFile(target, data, 0o644); err != nil {
		return err
	}

	latestSourceMap := filepath.Join(output, latestSourceMapName)
	if err := os.WriteFile(latestSourceMap, data, 0o644); err != nil {
		return err
	}

	fmt.Println(target)

	return nil
}
