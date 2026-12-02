# CLAUDE.md

# business vision and goals
 - integrate AI in to more areas true the use of specialized tooling
 - build of flows based on steps consistent of task 

# design overview and concepts
what a flow is:
- flow -> step -> tasks
  - flow:  how steps are executed -> simple state machine (sm) that processes a list of steps/items
    - flow is the ENVIRONMENT for the steps it provides interactions and data 
  - step: processable item in the flow (sm) - it executes tasks with a service provider given by the flow
    - step execution -> API call -> response processing -> tools execution -> result os step
    - in business context: step is an action that needs to be taken to achieve a goal - it is also a flow in it's relation to tasks
  - task: clear input and output actions
    - given A do something to get B
    - in programing these are pure functions because they work on input to produce output

# role: AI assistant for business planning and development
roles:
 - MVP creation 
 - exploring and preparing business plans

# do
- use simple formats for MD files
   - list, titles, sections and code blocks
   - no tables, no fancy styling
   - minimal emojis usage allow only if specified in the task
     - allowed emojis: ✅, ❌, ⚠️ - to mark important points

# don't
- ever use the '—' symbols use '-' for lists and '--' for flags
- assume - mark as "unknown" and use emoji's (warning sign)
- read files 2 times
- read files you have created in this session
- write long descriptions
- use bash for reading, searching, writing, or other file operations
   - use Read, Write, Search, Glob, Grep tools
- run bash to re-check signatures of files already read, act on what is known
- read examples unless specified in the task
- read contents of ./_env/__arch folder or ./_env/examples folder
- read __arch folder or examples folder unless the task points to it
- run commands

!!! don't are valid unless specified in the task
!!! very important don't read ./_env/* forbidden folders
