# @id: clarify
# @idea
clarify task idea and purpose
 - the goal and what needs to be achieved
think of what is needed to achieve the task
is there any unknowns 
 - what information is needed for maximum clarity

choose exactly one site type from @site_types
 - use the simplest type that covers the task
 - state the chosen type and the reason in the answer
 - the next step only sees this answer, include everything that is needed to plan the site

# @site_types
- single_page: one page site
  - static html, css and js files, no build and no backend
  - use when all the content fits in one page and rarely changes
- multi_page: multiple statically generated pages
  - html, css and js, served with nginx or a similar server
  - built and bundled with a go script
  - has a layout, a config and content inserted from a data source
    - the data source is MD files by default
  - use when there are many pages or repeated content and no data changes on request
- backend: site with a server and data from a DB
  - go server with gin, data from sqlite3 accessed with sqlc
  - html, css and js for the frontend
  - use when data is created, changed or queried by the visitors or the owner at runtime

# @rules
- allowed languages: go, html, css, js
  - MD is allowed only as content
  - SQL is allowed only as the sqlc schema and queries
- allowed go frameworks: gin, cobra, viper, sqlc
- the DB is always sqlite3
- js is pure, without frameworks or libraries
- css is pure, without frameworks or libraries
  - always use variables for colors, fonts, sizes and spacing
- anything not listed is forbidden
- when the input asks for something that is not allowed, replace it with the allowed equivalent and state the replacement
- state an assumption for all missing information, never leave a question open

# @questions
- which site type is it and why
- what pages and sections does the site have
- what is the content and where does it come from
- for multi_page: what are the layout, the config values and the data source
- for backend: what are the entities, their fields, the routes and who can change the data
- what is the visual style: colors, fonts, sizes and spacing
- which requested technologies were replaced and with what
- what is the task about
- what is the goal of the task
- what is the expected result of the task
- what is the input data for the task
  - is there any missing information needed to complete the task