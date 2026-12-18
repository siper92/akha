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

func runSite(input string, config *utils.Config, flags siteFlags) (err error) {
    siteFlow := utils.StopRun(site.SiteBuildParams{
        RunContext: utils.StopRun(flow.NewRunContext(flow.RunContextParams{
            BasePath:  config.CacheDir,
            StepDefs:  site.Steps,
            TaskInput: input,
            FlowID:    flags.flowID,
        })),
		Store: utils.StopRun(flow.NewRepository(config)), // DB repository for flow state
		Cache: utils.StopRun(flow.NewCache(config)), // Cache for intermediate results
		APIProvider: utils.StopRun(flow.NewAPIServiceProvider(config)), // API service provider for external services
		// services are: AI (anthropic/v2) API calls
    }.Build())
    
    return site.HandleFlowResult(siteFlow.Run(ctx))
}
```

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