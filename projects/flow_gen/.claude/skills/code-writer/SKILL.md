---
name: "code-writer"
description: "Use when writes go code for the flow gen package, writing a platform view or updating the default one - knowledge about code and code patterns"
---

# Flow gen code writer

Read the source map first: `_env/.dev_cache/source_map_flow_gen_latest.goyml`. Reuse the types and packages it lists.

the flow machine is a state machine that runs steps
the main loop is:
clarify plan, task, implement
where clarify and plan + task are planning steps and implement is the coding step

## Hard rules
- No new dependencies. Use the standard library and what is already in `go.mod`.
- No code comments unless the task asks for them.
- No shell commands, except `just *`
    - gen after changing SQL in `_defs/db/`
    - test to run package tests
    - seed to create and example run context and db structure
- Never edit SQLC generated code. Change the SQL in `_defs/db/` and regenerate.

## Work order
1. Define the types and interfaces.
2. Choose the packages and files: one clear purpose per package, one main type per file.
3. Implement the methods.
4. Give each type useful zero or default values. If an example value for a test is hard to write, simplify the type.

## Core types
type: flow, step, task, service, run context
 - clarify plan, task, implement
role:
 - Flow: state machine and environment that runs the steps
 - Step: one iteration of the flow; uses services and runs tasks
 - Task: unit of work in a step: input in, output out
 - Service: AI and other APIs, cache, DB
 - Run context: run data and its tools: DB, `os.Root`, cache
changes flow state:
 - Flow: owns it
 - Step: yes, only through the data store
 - Task: never
 - Service: no
 - Run context: no

---

- A task may call services, including ones its step creates for it. It returns the result, and the step saves it.
- AI tools live inside the AI service folder.
- Services use the background context for their internal operations.

## Interfaces and DB
- Check every implementation at compile time: `var _ Store = &Repo{}`
- Use the repository pattern with one small interface per use case. One DB repo can implement several, such as tasks and plan boards.

## Errors
- In `cmd/`, the CLI and web views, exit through `utils`:
  - `utils.StopRun(value, err)` returns the value or exits
  - `utils.StopOnError(err)` exits on error
- Everywhere else, return errors the standard Go way.
- Both helpers skip deferred calls. Once a resource that must be closed is open, return the error instead.
- Name the action and the value that failed: `read input exmp.md: no such file`
- The CLI prints `Error: <message>` to stderr and exits with code 1.

## Commands
One command per file in `cmd/`, always in this order:
1. `<name>Flags` struct with all flags
2. `new<Name>Cmd`: use, short text, args, one call to run
3. `bind`: one line per flag
4. `run<Name>(ctx, flags, ...)`: the work
5. Helpers: return errors, never exit

```go
type siteFlags struct {
	flowID string
}

func newSiteCmd(config *utils.Config) *cobra.Command {
	var flags siteFlags
	cmd := &cobra.Command{
		Use:   "site <input>",
		Short: "build a site",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			// init and more
			utils.StopOnError(runSite(cmd.Context(), flags, config, args[0]))
			// after run cleanup and metrics 
		},
	}
	flags.bind(cmd)
	return cmd
}

func (f *siteFlags) bind(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.flowID, "flow-id", "", "id of the flow to run")
}

func runSite(ctx context.Context, flags siteFlags, config *utils.Config, input string) error {
	rc := utils.StopRun(flow.NewRunContext(ctx, flow.RunContextParams{
		BasePath:  config.RunDir,
		StepDefs:  site.Steps,
		TaskInput: input,
		FlowID:    flags.flowID,
	}))

	siteFlow := utils.StopRun(site.SiteBuildParams{
		RunContext:  rc,
		Store:       rc.Repo,
		Cache:       utils.StopRun(cache.New(config, rc.FlowID)),
		APIProvider: utils.StopRun(api.New(config)),
	}.Build())
	defer siteFlow.Close()

	return site.HandleFlowResult(siteFlow.Run(ctx))
}
```

- `main.go` holds only `main` and `newRootCmd`. `main` runs `utils.StopOnError(newRootCmd().ExecuteContext(ctx))`.
- Use `Run`, not `RunE`.
- Flag names are kebab-case. Descriptions are lowercase with no final dot.
- Mark required flags in `bind`: `utils.StopOnError(cmd.MarkFlagRequired("path"))`
- No flag name constants, no loose flag variables, no viper in `cmd/` (viper is only for `utils.Load`).

## Run context files
Everything a run creates stays in its own folder:
 - the run folder is in `<flow id>/exec/<run_id_timestamp>/`
```
<flow id>/
  exec/
    flow_input
    <run_ID_*_yyyy_mm_dd_hh_mm_ss>/
      <step>_input.md
      <step>_output.<md|json|...>
      <step>/
        <task>_input.md
        <task>_output.<md|json|...>
  prompts/<step>/<step_*>.md
  output/
  .versioned.yaml
  gen.db
  metrics.jsonl
```

- `*_input` is the AI call and `*_output` is its response.
- `prompts/` holds the files used to build each step prompt, `output/` the generated site, `gen.db` the flow state and per-run metrics.
- The cache is in memory and ends with the run. Never keep data there that a later run needs.
- `just seed` creates the DB from the files of a run context, or a new sample context when there is none.

## Platform web view
`platform/view/` renders HTML, CSS and JS per request. Views are stateless: rebuild everything from the request parameters.

Default layout:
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
- @source_map - _env/.dev_cache/source_map_flow_gen_latest.goyml

# don't
- use external libraries
- add comments to code unless specified in the task
- use bash tools or commands