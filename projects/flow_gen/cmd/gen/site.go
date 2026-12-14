package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/siper92/akha/projects/flow_gen/internal/utils"
	"github.com/spf13/cobra"

	"github.com/siper92/akha/projects/flow_gen"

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
	flowName   string
	step       string
	logLevel   string
	debug      bool
}

func runSite(ctx context.Context, inputPath string, flags siteFlags) (err error) {
	config, err := utils.Load(flags.configPath, flags.configOptions()...)
	if err != nil {
		return err
	}
	utils.InitDebugger(config, os.Stdout)

	input, err := readInput(ctx, inputPath)
	if err != nil {
		return err
	}

	// ######################################################
	params, err := site.NewParams().
		AddStore(openStore).
		AddCacheDir(config.CacheDir).
		AddStepDefs(flow_gen.Steps).
		AddInput(input).
		AddFlowName(flags.flowName).
		OnlyStep(flow.StepID(flags.step)).
		AddFlowGraph(site.SiteFlowGraph).
		AddStep(
			site.NewClarifyStep(site.StepConfig{
				Model: ai.GetConfigModelLevel(),
			}),
			site.NewPlanStep(site.StepConfig{
				Model: ai.GetConfigModelLevel(),
			}),
			site.NewTaskStep(site.StepConfig{
				Model: ai.GetConfigModelLevel(),
			}),
			site.NewImplementStep(site.StepConfig{
				Model: ai.GetConfigModelLevel(),
			}),
		).
		AddServices(func(ctx context.Context, rc site.RunContext, run db_sdk.FlowRun) (*service.FlowService, error) {
			return newSiteServices(ctx, config, rc, run)
		}).
		Build()
	if err != nil {
		return err
	}

	siteFlow, err := site.NewSiteBuildFlow(ctx, params)
	if err != nil {
		return err
	}

	defer func() {
		if closeErr := siteFlow.Close(); err == nil {
			err = closeErr
		}
	}()

	utils.Info("flow: %s, step: %s", siteFlow.Name(), siteFlow.Info().CurrentStep())
	result := siteFlow.Run(ctx)
	// ######################################################
	if result.Err != nil {
		return fmt.Errorf("%w, continue with --flow %s", result.Err, siteFlow.Name())
	}

	for _, record := range result.History {
		utils.Info("%s: %s in %s", record.Step, record.Result.Outcome, record.Duration)
	}

	utils.Info("site: %s", filepath.Join(config.OutputDir, siteFlow.Name()))

	return nil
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
			return runSite(cmd.Context(), args[0], flags)
		},
	}

	cmd.Flags().StringVar(&flags.configPath, "config", "", "config file, default is .env")
	cmd.Flags().StringVar(&flags.flowName, "flow", "", "name of a flow to continue")
	cmd.Flags().StringVar(&flags.step, "step", "", "run only this step, later steps need --flow")
	cmd.Flags().BoolVar(&flags.debug, "debug", false, "set the log level to debug and log to the console")

	return cmd
}

func openStore(ctx context.Context, path string) (db.Store, error) {
	return db.Open(ctx, path)
}

// newSiteServices roots the services in the run folder:
// the step files go to the execution folder, the metrics to the run folder.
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

func readInput(ctx context.Context, path string) (string, error) {
	dir, err := vfs.OpenDisk(filepath.Dir(path))
	if err != nil {
		return "", err
	}

	input, err := dir.ReadFile(ctx, filepath.Base(path))
	utils.Debug("input: %s, %d bytes", path, len(input))

	return input, err
}
