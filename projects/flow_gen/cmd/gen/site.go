package main

import (
	"os"

	"github.com/siper92/akha/projects/flow_gen/internal/utils"
	"github.com/spf13/cobra"

	"github.com/siper92/akha/projects/flow_gen/internal/flow"
	"github.com/siper92/akha/projects/flow_gen/internal/flow/site"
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
			config := utils.MustVal(utils.Load(flags.configPath, flags.configOptions()...))
			utils.InitDebugger(config, os.Stdout)
			input := utils.MustVal(os.ReadFile(args[0]))

			siteFlow := utils.MustVal(site.SiteBuildParams{
				RunContext: utils.MustVal(flow.NewRunContext(cmd.Context(), flow.RunContextParams{
					BasePath:  config.CacheDir,
					StepDefs:  site.Steps,
					TaskInput: input,
					FlowID:    flags.flowID,
				})),
			}.Build())

			utils.StopOnError(site.HandleFlowResult(siteFlow.Run(cmd.Context())))
		},
	}

	cmd.Flags().StringVar(&flags.configPath, "config", "", "config file, default is .env")
	cmd.Flags().StringVar(&flags.flowID, "flow", "", "id of a flow to continue")
	cmd.Flags().StringVar(&flags.step, "step", "", "run only this step, later steps need --flow")
	cmd.Flags().BoolVar(&flags.debug, "debug", false, "set the log level to debug and log to the console")

	return cmd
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
