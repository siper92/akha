# @id: plan
# @idea
plan the steps to achieve the task
- split in sections/stories 
 - collections of "tasks" with an overarching goal
 - break down the task into smaller steps

for software packages use @software_flow_to_build

follow this outline to define the package and its components
 - don't actually write the code, just add answers to the outline/API of the package
 - and define a task step with 
 - don't write comments in answers

## @software_flow_to_build
 - define algorithms used in package
   - this includes libraries and frameworks
per file in package
 - define interfaces
 - define data structures 
 - define methods of structs and functions

# @site_types
use the site type chosen in the input, if there is none choose the simplest that covers the task
- single_page: one page site
  - plan the static files: index.html, css and js
  - plan the sections of the page
- multi_page: multiple statically generated pages
  - html, css and js, served with nginx or a similar server
  - plan the go script that builds and bundles the site
  - plan the layout, the config and the content
    - content is inserted from a data source, MD files by default
  - plan the build output folder, it has only static files
- backend: site with a server and data from a DB
  - plan the go server with gin: routes, handlers and start command
  - plan the sqlite3 schema and the sqlc queries
  - plan the html, css and js of the frontend

# @rules
- allowed languages: go, html, css, js
  - MD is allowed only as content
  - SQL is allowed only as the sqlc schema and queries
- allowed go frameworks: gin, cobra, viper, sqlc
  - use cobra for commands and viper for config
- the DB is always sqlite3
- js is pure, without frameworks or libraries
- css is pure, without frameworks or libraries
  - always use variables for colors, fonts, sizes and spacing
  - plan one css file that defines all the variables
- anything not listed is forbidden
- when the input asks for something that is not allowed, replace it with the allowed equivalent and state the replacement
- before the first story write the site type, the stack, the file structure and the replacements
  - the next steps only see this answer
- don't plan parts that belong to another site type
- apply @software_flow_to_build only to the go packages

# @answers
## @format
```
# <story name>
definition: <story definition>
aim: <story aim>
## @task_list
### task <task name>
definition: <task definition>
.....
# story <story name>
..
```

# @rate
- is the plan split into clear sections that don't overlap
- are the tasks in the story unique and properly ordered
- is the plan relevant to the task
  - are the steps clear and make sense in the context of the task
