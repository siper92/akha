# flow generator

idea: easy creation of flows with steps witch leverage AI to generate results

# flow explanation
- flow controls the data and it's the env in witch the steps are executed
- steps are iterations in the program that needs to be executed
- task are unit of works witch are pure 
  - they only get input return output nut dont change env 
  - task might talk to API's

## definitions
flow: the main state machine (exec environment)
step: a single step/iteration in the flow 
  - uses service providers modifies the flow state
  - uses a data store to access the flow state
  - only steps modify the flow state true the data store

task: unit of work ran in a step
  - gets input, returns output, 
  - uses service providers 
    - the SP can be initialized in the step not the same type as the flow SP
  - pure function, does not modify the flow state

# Code style and patterns
- all services use the background context for their internal operations
- key point: 
  - error explicit exit
  - direct handled output
  - flow based design
  - composition + explicit exit 
     - internal code follows standard go patterns - _, err :=
```go
package code_example

func runSite(ctx context.Context, flags siteFlags, config *utils.Config, input string) error {
	rc := utils.StopRun(flow.NewRunContext(ctx, flow.RunContextParams{
		BasePath:  config.RunDir,
		StepDefs:  site.Steps,
		TaskInput: input,
		FlowID:    flags.flowID,
	}))

	siteFlow := utils.StopRun(site.SiteBuildParams{
		RunContext:  rc,
		Store:       rc.Repo, // DB repository for flow state
		Cache:       utils.StopRun(cache.New(config, rc.FlowID)), // in memory, lives as long as the run
		APIProvider: utils.StopRun(api.New(config)), // AI (anthropic/v2) API calls
	}.Build())
	defer siteFlow.Close()

	return site.HandleFlowResult(siteFlow.Run(ctx))
}
```

## Commands and flags
The design aims for easy definition and one glance understanding. Every command file in `cmd/` has the same order:
1. `<name>Flags` struct: all flags of the command, always first in the file
2. `bind`: registers the flags, with name, default and description on one line
3. `new<Name>Cmd`: use, short text, args, then one call to run
4. `run<Name>(ctx, flags, ...)`: the work, flags are the first argument after ctx
5. helpers: return errors, never exit

```go
type sourceMapFlags struct {
	path        string
	output      string
	withPrivate bool
}

func (f *sourceMapFlags) bind(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.path, "path", "", "directory to parse recursively")
	cmd.Flags().StringVar(&f.output, "output", "", "directory for the source map file")
	cmd.Flags().BoolVar(&f.withPrivate, "with-private", false, "include private funcs and types")
	utils.StopOnError(cmd.MarkFlagRequired("path"))
	utils.StopOnError(cmd.MarkFlagRequired("output"))
}

func newSourceMapCmd() *cobra.Command {
	var flags sourceMapFlags
	cmd := &cobra.Command{
		Use:   "source-map",
		Short: "Write a source map of a go module",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			utils.StopOnError(runSourceMap(cmd.Context(), flags))
		},
	}
	flags.bind(cmd)

	return cmd
}
```

- one command per file, `main.go` holds only `main` and `newRootCmd`
- `main` is one line of work: `utils.StopOnError(newRootCmd().ExecuteContext(ctx))`
- use `Run`, not `RunE`: errors exit through `utils.StopRun` (value + error) or `utils.StopOnError` (error only)
- an error prints `Error: <message>` to stderr and exits with code 1
- error messages name the action and the value that failed: `read input exmp.md: no such file`
- `StopRun` and `StopOnError` skip deferred calls: after a resource is open, return the error if the resource must be closed
- flag names are kebab-case, descriptions are lowercase with no dot at the end
- no flag name constants, no loose flag variables, no viper in `cmd/` (viper is only for `utils.Load`)

## Run context files
- everything a run creates is in `<RUN_DIR>/<flow id>/`: DB, step files, AI calls, and the generated site in `output/`
- the cache is in memory and is lost when the run ends, never use it for data that a later run needs
- `akha_utils seed` creates the DB of a run context from its files, or a new sample context when there is none

```UI_definition_sudo_code
// this shows UI and data structure of structs
Row(
    logo (image + text) - left
    search(/search - large all in one search button for all data) - center
)
Row(
    Menu.Horizontal.List(
        - list of steps as a menu name is the ID (clarify, plan, tasks, implement) 
         - implement has a list of stories by id and param (smaller text less emphasis)
         - use a list menu with nice contrast and hover effect
         - make a good css drop down for data visualization
    )
)
Row(
    Cols: 3
    [
        Col(
            - same step list but with a vertical menu and more detail 
            - the implement still only shows the stories and not the tasks
        )
        Col(
            - story renderer (the MD story renderer of a given step)
            - edit button for the MD that was used to run a STEP(here we create versions of steps)
        )
        Col(
           - doc structure renderer (the MD doc structure of the task)
            - shows titles and subtitles of the doc
            - there the idea of renderer is reinforced with a MD preview renderer on the folder structure data
        )
    ]
)
```

# do
- use sqlc via `just gen` to generate the DB tables and queries
 - if available use only the source map - _env/.dev_cache/source_map_flow_gen_latest.goyml

# don't
- use external libraries
- add comment to code unless specified in the task
- add `just` commands unless specified in the task
- use bash tools or commands
- use any commands 