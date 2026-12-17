package main

import (
	"context"
	"os"
	"path/filepath"

	"github.com/siper92/akha/projects/flow_gen/internal/utils"
	"github.com/spf13/cobra"

	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	"github.com/siper92/akha/projects/flow_gen/internal/flow/site"
	db_sdk "github.com/siper92/akha/projects/flow_gen/internal/sdk/db-sdk"
	"github.com/siper92/akha/projects/flow_gen/internal/service"
	"github.com/siper92/akha/projects/flow_gen/internal/service/ai"
	"github.com/siper92/akha/projects/flow_gen/internal/service/db"
	"github.com/siper92/akha/projects/flow_gen/internal/service/metrics"
	"github.com/siper92/akha/projects/flow_gen/internal/service/vfs"
)

type siteFlags struct {
	configPath string
	flowID     string
	step       string
	logLevel   string
	debug      bool
}

func runSite(ctx context.Context, input string, config *utils.Config, flags siteFlags) (err error) {
	siteFlow := utils.StopRun(site.SiteBuildParams{
		RunContext: utils.StopRun(flow.NewRunContext(ctx, flow.RunContextParams{
			BasePath:  config.CacheDir,
			StepDefs:  site.Steps,
			TaskInput: input,
			FlowID:    flags.flowID,
		})),
	}.Build())

	return site.HandleFlowResult(siteFlow.Run(ctx))
}

func (f siteFlags) configOptions() []utils.Option {
	if f.debug {
		return []utils.Option{
			utils.WithDebugLevel(utils.DebugLevelDebug),
			utils.WithDebugOutput(utils.DebugOutputStdout),
		}
	}

	if f.logLevel != "" {
		return []utils.Option{utils.WithDebugLevel(f.logLevel)}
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
			config, err := utils.Load(flags.configPath, flags.configOptions()...)
			if err != nil {
				return err
			}
			utils.InitDebugger(config, os.Stdout)

			input, err := os.ReadFile(args[0])
			if err != nil {
				return err
			}

			return runSite(cmd.Context(), string(input), config, flags)
		},
	}

	cmd.Flags().StringVar(&flags.configPath, "config", "", "config file, default is .env")
	cmd.Flags().StringVar(&flags.flowID, "flow", "", "id of a flow to continue")
	cmd.Flags().StringVar(&flags.step, "step", "", "run only this step, later steps need --flow")
	cmd.Flags().BoolVar(&flags.debug, "debug", false, "set the log level to debug and log to the console")

	return cmd
}

func openStore(ctx context.Context, path string) (db.Store, error) {
	return db.Open(ctx, path)
}

func newSiteServices(ctx context.Context, config *utils.Config, rc site.RunContext, run db_sdk.FlowRun) (*service.FlowService, error) {
	cache, err := vfs.NewDisk(rc.ExecPath())
	if err != nil {
		return nil, err
	}

	output, err := vfs.NewDisk(filepath.Join(config.OutputDir, run.Name))
	if err != nil {
		return nil, err
	}

	recorder, err := metrics.NewRecorder(ctx, run.ID, rc.Store, rc.Files)
	if err != nil {
		return nil, err
	}

	return service.NewFlowService(service.Params{
		AI:      ai.NewAnthropic(config),
		Output:  output,
		Cache:   cache,
		DB:      rc.Store,
		Metrics: recorder,
	}), nil
}
