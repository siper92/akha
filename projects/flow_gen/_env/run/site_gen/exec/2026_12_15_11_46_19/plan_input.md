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

# @input
# Clarify: Travel Guide Site

## general

- Goal: a multi-page static website with travel guides for cities, where each city has its own page.
- What is missing from the prompt:
  - which cities, and how many
  - who writes the content and in what form
  - the site name, branding, and language(s)
  - the target country or region of the traveler
  - hosting and domain
  - whether the guides need maps, prices, or booking links
- Resources available: only the prompt. There is no existing content, design, imagery, or hosting. Content will be assumed or drafted as placeholder text and images.
- How the result will be used:
  - travelers read the guides before or during a trip
  - the site owner adds or updates city guides over time
- Execution environment:
  - a static site generator with a Node-based toolchain (for example Astro, Eleventy, or a static export mode of a React framework)
  - Markdown or structured data files as the content source
  - a static hosting service that serves prebuilt files
  - a modern desktop and mobile browser as the target

## site

### type

- Static website, generated ready. All city data is included in the build output and served as plain HTML, CSS, and minimal JavaScript.
- Pre-built, not rendered on request. The build runs before deployment.
  - The site is rebuilt whenever city content or shared layout changes.
  - The build runs manually or automatically when content is committed to the repository.
- No backend:
  - no API
  - no database
  - no server-side rendering on the fly
  - no user accounts, comments, or forms
- Search, if included, is client-side over a prebuilt index.
- Multi-page, not single-page. Each city has its own URL and can be linked to directly.

### audiences

- Visitors (travelers) are the main audience.
  - New visitors want to quickly understand what a city offers and whether it fits their trip.
  - Returning visitors want to jump to a specific topic (food, transport, practical info) or a city they already chose.
- Site owner or editor is the only role that changes content. They do not use the site itself.
- There are no members or logged-in users.

### what the site conveys

- Each city should answer the traveler's core questions quickly:
  - what the city is like and why to visit
  - when to go
  - how to get there and get around
  - main sights and neighborhoods
  - food and local specialties
  - practical information (currency, language, budget, safety, etc.)
  - suggested itineraries for a short stay
- The shortest path matters:
  - from the home page to any city guide in one or two clicks
  - from a city page to any section within it without long scrolling
  - from a city page to the next or previous city

### data shown

- Per city:
  - name, country or region, and a short summary
  - hero image and a small image set
  - best season and typical trip length
  - sections with text and lists of places (name, short description, category)
  - practical facts
- Site-wide:
  - list of all cities, grouped by country or region
  - category labels used across cities

### pages and routing

- Home page: short introduction, featured cities, and an entry point to browse all cities.
- Cities index page: all cities, grouped by country or region.
- City page: one per city, containing all guide sections. Sections are reachable via an in-page section menu.
- Supporting pages: an about page and a not-found page. Region or country pages are not required at launch, but the structure should allow them later.
- Routing:
  - each city is reached through a readable path based on its name
  - paths are fixed at build time
  - a city page links back to the cities index through breadcrumbs

### menu structure

- Main menu (top, all pages):
  - Home
  - Cities
  - About
- City page section menu:
  - anchor links to the sections of the guide (sticky on desktop, collapsible on mobile)
- Footer:
  - links to the main pages
  - site name and short credit line
- Navigation between cities:
  - previous and next city links at the bottom of each city page

## style

- Flat and minimal, with clean layouts, clear hierarchy, and generous spacing. Material-like elevation is not needed.
- Main colors:
  - a calm blue as the primary color, representing sky, sea, and travel
  - a warm orange as the accent, used sparingly for links, buttons, and highlights, representing discovery and warmth
  - neutral tones (off-white background, dark gray text) for readability
- Contrast:
  - dark text on light backgrounds for body content
  - the accent is never the only signal for meaning
  - text and interactive elements meet at least WCAG AA contrast
- Idea connection: the site should feel trustworthy and inviting, so the blue supports clarity and reliability while the orange adds energy for destinations.
- Typography: one sans-serif family for headings and body text, with a clear size scale.

## assets

- Images:
  - one hero image per city
  - a small gallery of two to four images per city
  - optimized for web and sized for mobile and desktop
  - sourced from the owner or a licensed stock provider
- Fonts: one open-source web font, self-hosted with the site.
- Icons: a small flat icon set for categories such as food, sights, transport, and practical info.
- Logo: a simple text wordmark, since no logo is provided.
- Maps: not included in the first version. If added later, a static map image per city is the simplest option.

## next step

The plan step will define how this is built: the content model for cities and their sections, the page templates, the shared layout components, the build pipeline, and the packages needed. This step does not cover those details yet.

## assumptions

- The site is in English, and the language can be extended later.
- The site has a placeholder name ("Travel Guides") until the owner provides one.
- The number of cities at launch is small, between five and fifteen.
- Each city guide has the same set of sections so the pages stay consistent.
- Content is written by the site owner in plain text or Markdown with simple structured fields for places and facts.
- Content is drafted by the implementer as sample text where the owner has not provided it.
- Images are placeholders until the owner provides licensed photos.
- Hosting is a static file host with no server-side features.
- Builds are triggered manually or by a commit, not by a scheduled job.
- No user accounts, comments, reviews, bookings, or payments exist.
- No interactive maps are needed at launch.
- Search is optional and, if included, is client-side only.
- Visitors access the site mainly on mobile devices as well as desktop, so layouts must be responsive.
- No analytics, cookie banner, or privacy consent flow is required at launch, unless the owner adds analytics later.
- Region and country pages are not part of the initial pages but are compatible with the planned structure.
- The site owner accepts a single visual style and does not need theming or dark mode at launch.
- A single web font family is sufficient for the typography.
- The logo is a text wordmark until a logo is supplied.
- Prices and practical facts are approximate and updated by the owner when needed.
- Travelers are assumed to be planning trips of a few days to a couple of weeks.