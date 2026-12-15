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

# do
 - use sqlc via `just gen` to generate the DB tables and queries
 - if available use only the source map - _env/.dev_cache/source_map_flow_gen_latest.goyml

# don't`
- use external libraries
- add comment to code unless specified in the task
- add `just` commands unless specified in the task
- use bash tools or commands
- use any commands 