package main

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/siper92/akha/projects/flow_gen/internal/cfg"
	"github.com/siper92/akha/projects/flow_gen/internal/debug"
	"github.com/siper92/akha/projects/flow_gen/internal/flow/site"
	"github.com/siper92/akha/projects/flow_gen/internal/service/ai"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
)

const (
	flagDebug    = "debug"
	flagLogLevel = "log-level"
)

type siteFlags struct {
	configPath string
	flowName   string
	logLevel   string
	debug      bool
}

func (f siteFlags) configOptions() []cfg.Option {
	if f.debug {
		return []cfg.Option{
			cfg.WithDebugLevel(cfg.DebugLevelDebug),
			cfg.WithDebugOutput(cfg.DebugOutputStdout),
		}
	}
	if f.logLevel != "" {
		return []cfg.Option{cfg.WithDebugLevel(f.logLevel)}
	}

	return nil
}

func newSiteCmd() *cobra.Command {
	var flags siteFlags
	cmd := &cobra.Command{
		Use:   "site <input file>",
		Short: "Generate a site from an input file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runSite(cmd.Context(), args[0], flags)
		},
	}

	cmd.Flags().StringVar(&flags.configPath, "config", "", "config file, default is .env")
	cmd.Flags().StringVar(&flags.flowName, "flow", "", "name of a flow to continue")
	cmd.Flags().StringVar(&flags.logLevel, flagLogLevel, "", "log level: debug, info, warn or error, default is the config value")
	cmd.Flags().BoolVar(&flags.debug, flagDebug, false, "set the log level to debug and log to the console")
	cmd.MarkFlagsMutuallyExclusive(flagDebug, flagLogLevel)

	return cmd
}

func runSite(ctx context.Context, inputPath string, flags siteFlags) (err error) {
	config, err := cfg.Load(flags.configPath, flags.configOptions()...)
	if err != nil {
		return err
	}

	debug.Debug("config: log_level=%s db=%s cache=%s output=%s model=%s max_tokens=%d max_tool_rounds=%d",
		config.DebugLevel, config.DB, config.CacheDir, config.OutputDir,
		config.Model, config.MaxTokens, config.MaxToolRounds)

	input, err := readInput(ctx, inputPath)
	if err != nil {
		return err
	}

	debug.Debug("input: %s, %d bytes", inputPath, len(input))

	store, err := db.Open(ctx, config.DB)
	if err != nil {
		return err
	}

	defer func() {
		if closeErr := store.Close(); err == nil {
			err = closeErr
		}
	}()

	siteFlow, err := site.NewSiteBuildFlow(ctx, site.Params{
		Config:   config,
		Store:    store,
		AI:       ai.NewAnthropic(config),
		Input:    input,
		FlowName: flags.flowName,
	})
	if err != nil {
		return err
	}

	debug.Info("flow: %s, step: %s", siteFlow.Name(), siteFlow.Info().CurrentStep())
	result := siteFlow.Run(ctx)

	if result.Err != nil {
		return fmt.Errorf("%w, continue with --flow %s", result.Err, siteFlow.Name())
	}

	for _, record := range result.History {
		debug.Info("%s: %s in %s", record.Step, record.Result.Outcome, record.Duration)
	}

	debug.Info("site: %s", filepath.Join(config.OutputDir, siteFlow.Name()))

	return nil
}

func readInput(ctx context.Context, path string) (string, error) {
	dir, err := vfs.OpenDisk(filepath.Dir(path))
	if err != nil {
		return "", err
	}

	return dir.ReadFile(ctx, filepath.Base(path))
}
