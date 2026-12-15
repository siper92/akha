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
# Clarification: Travel Guide Site

## General

- **Goal:** Build a multi-page static website with travel guides for cities. Each city has its own page with practical and inspirational information for travelers.
- **Missing from the prompt:** The number of cities, the language, the content source, the brand, the visual references, and the hosting target are not specified. All of these are covered in the assumptions section.
- **Available resources:**
  - Only the prompt itself. No existing content, brand, images, or design files.
  - Content has to be drafted from general knowledge and marked for review by the site owner.
- **How the result will be used:**
  - Visitors read the guides on desktop and mobile, often while planning or during a trip.
  - The site owner adds or updates cities and content over time.
  - The output is deployed as plain files to a static host.
- **Environment:**
  - A static site generator running on a modern JavaScript-based toolchain.
  - Content stored as structured text files (for example Markdown with front matter) so the owner can edit without touching layout code.
  - Plain CSS, minimal or no client-side JavaScript.
  - Output: HTML, CSS, images, and fonts that any static host can serve.

## Site

### Type

- **Static, pre-built.**
  - All pages are generated ahead of time as HTML files.
  - The output is ready to serve with no server-side rendering.
  - A full rebuild on every content change is acceptable because the site is small.
  - The build runs locally on demand or automatically when content is pushed to the repository.

### Backend

- **No backend.**
  - No API, no database, no user accounts, no forms, no comments.
  - No server-side rendering of data on the fly.
  - Any dynamic behavior (such as a simple city filter) runs in the browser on pre-built data.

### Structure

- **Multi-page.**
  - One home page, one page per city, and a few supporting pages.
  - Each city page is a full document that can be linked and indexed on its own.

## Audiences

- **New visitor planning a trip:**
  - Wants to find a city quickly, get an overview, and see what to do, when to go, and how to get around.
- **Returning visitor:**
  - Wants to jump directly to a known city or a specific section, such as food or transport.
- **Visitor on mobile during a trip:**
  - Needs quick-to-scan, short sections and fast loading on weak connections.
- **Site owner (author and editor):**
  - Adds cities, edits text, replaces images, and rebuilds the site.
  - Does not need an admin interface.

### What the site conveys

- Trustworthy, practical, and inspiring guidance about each city.
- A clear path from the home page to any city, and from any city to the information the visitor needs.
- Shortest path matters: a visitor should reach the key facts of any city within two clicks from the home page.

### Data each city page needs to show

- Overview: short description, highlights, and a hero image.
- Best time to visit: seasons, weather summary, and events.
- Getting there and getting around: airports, stations, local transport, and walkability.
- Where to stay: neighborhoods and their character.
- Things to see and do: sights, activities, and day trips.
- Food and drink: local dishes and typical places to eat.
- Practical information: currency, language, safety, customs, and etiquette.
- Sample itineraries: one to three days.
- Related cities: links to nearby or similar destinations.

## Pages and Routing

### Page list

- Home page:
  - Short intro to the site.
  - Grid or list of all cities with an image and a one-line description.
- City pages:
  - One per city, following the same section layout so visitors learn where to look.
  - Each section can be jumped to from a short in-page index.
- Supporting pages:
  - About the guides, including how content is sourced and when it was last reviewed.
  - Not found page.
- Optional page: all cities listing, only if the number of cities grows beyond what fits on the home page.

### Navigation

- Global header:
  - Site name linking to the home page.
  - Link to the list of cities, or a compact menu of cities.
  - Link to the about page.
- City page navigation:
  - In-page index of sections at the top.
  - Previous and next city links, or a short list of related cities at the bottom.
  - Back to home link.
- Footer:
  - Links to the about page and the home page.
  - Last updated information.

### Menu structure

- Home
- Cities
  - City A
  - City B
  - City C
  - Other cities
- About
  - Sources and review date

## Style

- **Visual direction:** flat design.
  - Solid color blocks, no gradients, minimal shadows.
  - Clear typography with generous spacing so content is easy to scan.
- **Main colors:**
  - A calm blue or teal as the primary color, associated with sea, sky, and open travel.
  - A warm accent such as sand or terracotta for links, buttons, and highlights, associated with warmth and exploration.
  - A near-white background and dark gray text for readability.
  - Text and background contrast must meet at least WCAG AA.
- **Connection between idea and style:**
  - Travel is about exploration and openness, which the bright, open palette reflects.
  - Flat design supports fast scanning and practical use on a phone during a trip.
- **Responsive:** mobile first, adapting to tablet and desktop.

## Assets

- **Images:**
  - One hero image per city, plus optional small images for sections.
  - Images must be optimized for the web and have descriptive alt text.
  - Placeholder images are needed until real photos are provided.
- **Fonts:**
  - One readable sans-serif for body text.
  - Optionally one display font for headings.
  - Fonts are self-hosted to avoid external requests.
- **Icons:**
  - A small, consistent set for section types, such as sights, food, transport, weather, and safety.
  - Simple flat style matching the overall design.
- **Maps:**
  - Either a simple static map image per city or a link to an external map service.
- **Brand:**
  - A placeholder site name and a simple wordmark or no logo.

## Assumptions

- The site covers an initial set of 5 cities. The structure must allow adding more cities without changes to the layout.
- The site is in English only, with a single language and no translations.
- Content is written by the team as a first draft and must be reviewed by the site owner before publication. Factual details such as prices, opening hours, and visa rules are marked as approximate with a review date.
- No live data is used. Weather information is a general seasonal summary, not a live forecast.
- No user accounts, comments, forms, newsletters, or analytics are included. No cookies are set.
- The site is hosted on any static hosting service with HTTPS.
- The site is built with a static site generator and content is stored as structured text files.
- The site owner can run a build locally or through a simple automated pipeline.
- Browser support covers the last two versions of major desktop and mobile browsers.
- Accessibility target is WCAG AA, including keyboard navigation and alt text.
- Performance target: pages load quickly on mobile with minimal JavaScript.
- SEO basics are included: a unique title and description per page, and a sitemap.
- Each city page uses the same section layout.
- Images are either provided by the owner or are placeholders with licensing to be confirmed before publication.
- There is no deadline, budget, or team size constraint, so free and open-source tools are preferred.
- Currency information is given in the local currency with an approximate USD equivalent, marked with a review date.
- Content updates happen periodically, not in real time, and a full rebuild is acceptable.
- The brand name and logo are placeholders until the owner decides on them.