package main

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	"github.com/siper92/akha/projects/flow_gen/internal/flow/site"
	"github.com/siper92/akha/projects/flow_gen/internal/service/api"
	"github.com/siper92/akha/projects/flow_gen/internal/service/cache"
	"github.com/siper92/akha/projects/flow_gen/internal/service/knowledge"
	"github.com/siper92/akha/projects/flow_gen/internal/service/sourcemap"
	"github.com/siper92/akha/projects/flow_gen/internal/utils"
)

type siteFlags struct {
	configPath string
	flowID     string
	step       string
	logLevel   string
	debug      bool
}

func newSiteCmd() *cobra.Command {
	var flags siteFlags
	cmd := &cobra.Command{
		Use:   "site <input file>",
		Short: "Generate a site from an input file",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			config := utils.StopRun(utils.Load(flags.configPath, flags.configOptions()...))
			utils.InitDebugger(config, os.Stdout)
			input := utils.StopRun(readSiteInput(args[0]))

			utils.StopOnError(runSite(cmd.Context(), flags, config, input))
		},
	}

	flags.bind(cmd)

	return cmd
}

func runSite(ctx context.Context, flags siteFlags, config *utils.Config, input string) error {
	rc := utils.StopRun(flow.NewRunContext(ctx, flow.RunContextParams{
		BasePath:  config.RunDir,
		StepDefs:  site.Steps,
		TaskInput: input,
		FlowID:    flags.flowID,
		StartStep: flow.StepID(flags.step),
		DBFile:    config.RunDB,
	}))

	siteFlow := utils.StopRun(site.SiteBuildParams{
		RunContext:       rc,
		Store:            rc.Repo,
		VersionService:   rc.Versions,
		Cache:            utils.StopRun(cache.New(config, rc.FlowID)),
		APIProvider:      utils.StopRun(api.New(config)),
		SourceMapService: utils.StopRun(sourcemap.New(config)),
		RunKnowledgeService: utils.StopRun(knowledge.New(knowledge.Params{
			FlowID:   rc.FlowID,
			Root:     rc.VirtualFS,
			Repo:     rc.Repo,
			Versions: rc.Versions,
			Layout:   rc.Layout,
		})),
		FlowSteps: site.DefaultSteps(site.DefaultStepConfigs(config)),
		SiteGraph: site.DefaultGraph(),
		Config:    config,
	}.Build())
	defer siteFlow.Close()

	if err := site.HandleFlowResult(siteFlow.Run(ctx)); err != nil {
		return fmt.Errorf("%w, continue with --flow %s", err, rc.FlowID)
	}
	utils.Info("site: %s", rc.OutputDir())

	return nil
}

func (f *siteFlags) bind(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.configPath, "config", "", "config file, default is .env")
	cmd.Flags().StringVar(&f.flowID, "flow", "", "id of a flow to continue")
	cmd.Flags().StringVar(&f.step, "step", "", "run only this step, later steps need --flow")
	cmd.Flags().StringVar(&f.logLevel, "log-level", "", "log level")
	cmd.Flags().BoolVar(&f.debug, "debug", false, "set the log level to debug and log to the console")
}

func (f *siteFlags) configOptions() []utils.Option {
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

func readSiteInput(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read input file %s: %w", path, err)
	}

	return string(data), nil
}
