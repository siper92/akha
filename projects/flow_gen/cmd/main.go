package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/siper92/akha/projects/flow_gen/internal/cfg"
	"github.com/siper92/akha/projects/flow_gen/internal/flow/site"
	"github.com/siper92/akha/projects/flow_gen/internal/service/ai"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := newRootCmd().ExecuteContext(ctx); err != nil {
		stop()
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:          "flow_gen",
		Short:        "Generate content with AI flows",
		SilenceUsage: true,
	}
	root.AddCommand(newSiteCmd())

	return root
}

func newSiteCmd() *cobra.Command {
	var configPath, flowName string
	cmd := &cobra.Command{
		Use:   "site <input file>",
		Short: "Generate a site from an input file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runSite(cmd, args[0], configPath, flowName)
		},
	}

	cmd.Flags().StringVar(&configPath, "config", "", "config file, default is .env")
	cmd.Flags().StringVar(&flowName, "flow", "", "name of a flow to continue")

	return cmd
}

func runSite(cmd *cobra.Command, inputPath, configPath, flowName string) (err error) {
	ctx := cmd.Context()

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
		Warn: func(format string, args ...any) {
			fmt.Fprintf(cmd.ErrOrStderr(), "warning: "+format+"\n", args...)
		},
	})
	if err != nil {
		return err
	}

	fmt.Fprintf(cmd.OutOrStdout(), "flow: %s, step: %s\n", siteFlow.Name(), siteFlow.Info().CurrentStep())
	result := siteFlow.Run(ctx)

	if result.Err != nil {
		return fmt.Errorf("%w, continue with --flow %s", result.Err, siteFlow.Name())
	}

	for _, record := range result.History {
		fmt.Fprintf(cmd.OutOrStdout(), "%s: %s in %s\n", record.Step, record.Result.Outcome, record.Duration)
	}

	fmt.Fprintf(cmd.OutOrStdout(), "site: %s\n", filepath.Join(config.OutputDir, siteFlow.Name()))

	return nil
}

func readInput(ctx context.Context, path string) (string, error) {
	dir, err := vfs.OpenDisk(filepath.Dir(path))
	if err != nil {
		return "", err
	}

	return dir.ReadFile(ctx, filepath.Base(path))
}
