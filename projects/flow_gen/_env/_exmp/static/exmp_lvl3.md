# travel guide site

create a multi page static website with travel guides for cities called "City Notes"
 - the goal is to help visitors plan a 2 to 3 day city trip
 - the owner edits only MD files and runs the build
 - no data changes on request

## layout of the project
- `content/cities/*.md` - one file for each city
- `content/pages/about.md` - about page
- `config.yaml` - site title, base url, navigation and number of guides on the home page
- `templates/` - go html templates
- `static/` - css and js
- `cmd/` - build script
- `dist/` - the generated site, served with nginx

## pages
- home `/`
  - title, short intro and the 3 newest guides by date
- guides `/guides/`
  - cards for all the cities ordered by name
  - filter by country, in the browser with js
- city `/guides/<slug>/`
  - title, country, date, summary and the MD content
  - table of contents made from the second level titles
  - links to the previous and the next city
- about `/about/`
  - content from `content/pages/about.md`
- not found `/404.html`
  - short message and a link to the home page

## content
- fields at the top of each city file
  - title, slug, country, date, summary
- body sections of each city
  - overview, places to see, places to eat, getting around
- cities
  - Sofia, Bulgaria, 2026-03-10
  - Lisbon, Portugal, 2026-04-22
  - Vienna, Austria, 2026-05-15
- write 4 places to see and 3 types of local food for each city
- use only well known places, do not invent restaurants or prices

## build
- go script with cobra and viper, the MD parser and the templates use only the standard library
- supported MD: titles, paragraphs, lists, links, bold, italic
- `build` command clears `dist/` and generates all the pages
- the build fails with the file name when a field is missing or a slug is repeated

## style
- colors: background #ffffff, text #1d2730, primary #0f6e84, accent #f2a541
- fonts: system sans-serif, 18px base size for articles
- spacing scale: 4px, 8px, 16px, 24px, 48px
- max article width 720px, max list width 1120px
- all colors, fonts, sizes and spacing are css variables
- no images

## behaviour
- the current page is marked in the navigation
- every page has its own title and meta description
- the whole site is readable when js is disabled, only the filter needs js

## rules
- no js or css libraries, no external requests
- no server code, only generated files and an nginx config

## expected result
- the build creates home, guides, 3 city pages, about and 404
- adding a fourth MD file and running the build adds a page and a card
- all the internal links work
