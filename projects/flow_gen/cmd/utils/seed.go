package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	"github.com/siper92/akha/projects/flow_gen/internal/flow/site"
	"github.com/siper92/akha/projects/flow_gen/internal/utils"
)

type seedFlags struct {
	path       string
	configPath string
}

func newSeedCmd() *cobra.Command {
	var flags seedFlags
	cmd := &cobra.Command{
		Use:   "seed",
		Short: "Seed the DB of a run context from its files",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			config := utils.StopRun(utils.Load(flags.configPath))
			utils.InitDebugger(config, os.Stdout)

			dir := utils.StopRun(resolveSeedDir(flags.path, config.RunDir))
			utils.StopOnError(os.MkdirAll(dir, 0o755))

			ctx := context.Background()
			rc := utils.StopRun(flow.NewRunContext(ctx, flow.RunContextParams{
				BasePath:  dir,
				StepDefs:  site.Steps,
				TaskInput: "seed input",
				FlowID:    filepath.Base(dir),
				DBFile:    config.RunDB,
			}))
			defer rc.Close()

			utils.StopOnError(rc.Init(ctx))

			result := utils.StopRun(site.Seed(ctx, rc))
			utils.Info("run context: %s", rc.RootDir)
			if result.Skipped {
				utils.Info("seed skipped, the DB is already seeded")
			}
			utils.Info("seeded steps: %v", result.Steps)
		},
	}
	flags.bind(cmd)

	return cmd
}

func (f *seedFlags) bind(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.path, "path", "", "run context dir")
	cmd.Flags().StringVar(&f.configPath, "config", "", "config file, default is .env")
}

func resolveSeedDir(path string, runDir string) (string, error) {
	if path != "" {
		abs := utils.StopRun(filepath.Abs(path))
		info := utils.StopRun(os.Stat(abs))

		if info.IsDir() {
			return abs, nil
		}

		return "", fmt.Errorf("resolve path %s: not a directory", path)
	}

	absRunDir := utils.StopRun(filepath.Abs(runDir))
	return filepath.Join(absRunDir, "site_seed_"+time.Now().Format("2006_01_02_15_04_05")), nil
}
