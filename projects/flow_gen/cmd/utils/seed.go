package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	"github.com/siper92/akha/projects/flow_gen/internal/flow/site"
	"github.com/siper92/akha/projects/flow_gen/internal/runctx"
	"github.com/siper92/akha/projects/flow_gen/internal/utils"
)

type seedFlags struct {
	path       string
	input      string
	configPath string
}

func (f *seedFlags) bind(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.path, "path", "", "run context dir")
	cmd.Flags().StringVar(&f.input, "input", "_env/_exmp/static/exmp_lvl1.md", "input file for a new context")
	cmd.Flags().StringVar(&f.configPath, "config", "", "config file, default is .env")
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

			utils.StopOnError(runSeed(cmd.Context(), flags, config))
		},
	}
	flags.bind(cmd)

	return cmd
}

func runSeed(ctx context.Context, flags seedFlags, config *utils.Config) error {
	dir, isNew, err := resolveSeedDir(flags.path, config.RunDir)
	if err != nil {
		return err
	}

	var input string
	if isNew {
		data, err := os.ReadFile(flags.input)
		if err != nil {
			return fmt.Errorf("read input file %s: %w", flags.input, err)
		}
		input = string(data)
	}

	rc := utils.StopRun(flow.NewRunContext(ctx, flow.RunContextParams{
		BasePath:  filepath.Dir(dir),
		StepDefs:  site.Steps,
		TaskInput: input,
		FlowID:    filepath.Base(dir),
		DBFile:    config.RunDB,
	}))
	defer rc.Close()

	result, err := site.Seed(ctx, rc, isNew)
	if err != nil {
		return fmt.Errorf("seed run context %s: %w", dir, err)
	}

	utils.Info("run context: %s", rc.RootDir)
	if result.Skipped {
		utils.Info("seed skipped, the DB is already seeded")

		return nil
	}
	utils.Info("seeded steps: %v", result.Steps)

	return nil
}

func resolveSeedDir(path string, runDir string) (string, bool, error) {
	var abs string
	if path != "" {
		var err error
		abs, err = filepath.Abs(path)
		if err != nil {
			return "", false, fmt.Errorf("resolve path %s: %w", path, err)
		}

		info, err := os.Stat(abs)
		switch {
		case err == nil:
			return classifyExistingPath(abs, info)
		case !errors.Is(err, fs.ErrNotExist):
			return "", false, fmt.Errorf("stat path %s: %w", abs, err)
		}
	}

	absRunDir, err := filepath.Abs(runDir)
	if err != nil {
		return "", false, fmt.Errorf("resolve run dir %s: %w", runDir, err)
	}

	newest, err := newestRunContext(absRunDir)
	if err != nil {
		return "", false, err
	}
	if newest != "" {
		if abs != "" {
			utils.Warn("path %s does not exist, using the newest run context %s", abs, newest)
		}

		return newest, false, nil
	}

	if abs != "" {
		return abs, true, nil
	}

	return filepath.Join(absRunDir, "site_seed_"+time.Now().Format("2006_01_02_15_04_05")), true, nil
}

func classifyExistingPath(abs string, info fs.FileInfo) (string, bool, error) {
	if !info.IsDir() {
		return "", false, fmt.Errorf("path %s is not a run context, it is not a directory", abs)
	}

	if hasMetaFile(abs) {
		return abs, false, nil
	}

	entries, err := os.ReadDir(abs)
	if err != nil {
		return "", false, fmt.Errorf("read dir %s: %w", abs, err)
	}
	if len(entries) > 0 {
		return "", false, fmt.Errorf("path %s is not a run context, %s is missing", abs, runctx.MetaFileName)
	}

	return abs, true, nil
}

func hasMetaFile(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, runctx.MetaFileName))

	return err == nil && !info.IsDir()
}

func newestRunContext(runDir string) (string, error) {
	entries, err := os.ReadDir(runDir)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read run dir %s: %w", runDir, err)
	}

	var newest string
	var newestTime time.Time
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		dir := filepath.Join(runDir, entry.Name())
		if !hasMetaFile(dir) {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			return "", fmt.Errorf("stat run context %s: %w", dir, err)
		}
		if newest == "" || info.ModTime().After(newestTime) {
			newest = dir
			newestTime = info.ModTime()
		}
	}

	return newest, nil
}
