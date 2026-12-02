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

func newSiteCmd() *cobra.Command {
	var configPath, flowName string
	cmd := &cobra.Command{
		Use:   "site <input file>",
		Short: "Generate a site from an input file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runSite(cmd.Context(), args[0], configPath, flowName)
		},
	}

	cmd.Flags().StringVar(&configPath, "config", "", "config file, default is .env")
	cmd.Flags().StringVar(&flowName, "flow", "", "name of a flow to continue")

	return cmd
}

func runSite(ctx context.Context, inputPath, configPath, flowName string) (err error) {
	config, err := cfg.Load(configPath)
	if err != nil {
		return err
	}

	input, err := readInput(ctx, inputPath)
	if err != nil {
		return err
	}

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
		FlowName: flowName,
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
