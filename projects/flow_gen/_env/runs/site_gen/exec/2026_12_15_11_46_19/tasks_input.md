# @idea

based on the plan create stories and steps describing how it will be implemented
- stories are usually 3-5 per plan
  - the least data provided in initial input the less the number of steps executed
- include all the steps/task
  - average story has 4 tasks/steps some like code design have more

!!! moto: min info min output, task and steps

# @answers
## @format
```json
{
  "stories": [
    {
      "story_name": "",
      "story_definition": "",
      "story_aim": "",
      "tasks": [
        {
          "task_name": "",
          "task_definition": ""
        }
      ]
    }
  ]
}
```

# @input
# Site definition

## Site type
- multi_page: one statically generated HTML page per route, built ahead of time by a Go build tool and served as plain files by nginx.
- Routes: `/`, `/cities/`, `/cities/<slug>/` (one per city), `/about/`, `/404.html`.

## Stack
- Go (standard library) build tool with cobra for commands and viper for configuration. No gin, sqlc, or database.
- html/template for the layout, page templates, and partials.
- Markdown subset for content only (city guides and the home and about pages).
- Pure CSS: one variables file and one styles file.
- Pure JS: two small scripts with no libraries.
- One self-hosted open-source font (Inter, weights 400 and 600) in woff2.
- Inline SVG for icons.
- Output folder `dist/` containing only static files, served by nginx.

## Replacements
- Node toolchain (Astro, Eleventy, React) is replaced by a Go build tool (cobra, viper, standard library).
- Markdown with YAML or structured data files is replaced by MD content with simple `key: value` front matter read by the build tool. No YAML, JSON, or TOML is used.
- A Markdown library (goldmark) is replaced by a minimal Markdown subset parser written with the standard library.
- Client-side search library and index file are replaced by a pure JS filter over the prerendered city list on the cities page.
- A YAML config file is replaced by viper defaults, environment variables (prefix `TG_`), and command flags.
- Image optimization tools are replaced by owner-supplied optimized files. The build copies them and generates `srcset` from `-800` and `-1600` variants when they exist.
- An icon set or icon font is replaced by inline SVG in html partials.
- A JS accordion library is replaced by the native `details` and `summary` elements.
- A web font CDN is replaced by a self-hosted woff2 file.
- Hosting with server features is replaced by nginx serving `dist/` as static files.
- Media queries use literal breakpoint values, because CSS custom properties cannot be used inside media queries. All other sizes, colors, fonts, and spacing come from variables.
- The preview server uses `net/http` from the standard library. It is a local preview only, not a backend.
- Maps, analytics, cookie banners, comments, forms, and booking are not included.

## Algorithms and libraries per Go package
- cmd: cobra command tree and flags, viper binding, `net/http` FileServer for preview.
- internal/config: viper defaults, `Unmarshal` with mapstructure tags, `os.Stat` checks, `errors.Join` for validation errors.
- internal/content: `bufio` line scanning with line numbers, `strings.Cut` for `key: value` and list parsing, `os.ReadDir` with sorted names, rune-based slug normalization, `sort.SliceStable` for ordering, `html/template` types for pre-escaped HTML, `errors.Join` for collecting all content errors.
- internal/markdown: line-based block state machine, `regexp` for inline bold and links, `html.EscapeString` for escaping.
- internal/site: map grouping, sorted slices, index-based neighbor lookup, view-model composition.
- internal/render: one template set per page (base, partials, page file), `html/template` FuncMap.
- internal/output: `os` file operations, `filepath.Clean` and prefix checks for safe paths, `regexp` scanning of `href` and `src` values for link checks.
- Tests: `testing` from the standard library.

## File structure
```
travelguides/
  go.mod
  go.sum
  main.go
  cmd/
    root.go
    build.go
    serve.go
  internal/
    config/
      config.go
    content/
      model.go
      frontmatter.go
      frontmatter_test.go
      loader.go
      city.go
      sections.go
      sections_test.go
      images.go
    markdown/
      parse.go
      inline.go
      parse_test.go
    site/
      routes.go
      routes_test.go
      navigation.go
      navigation_test.go
      pages.go
      build.go
    render/
      engine.go
    output/
      disk.go
      copy.go
  templates/
    base.html
    pages/
      home.html
      cities.html
      city.html
      about.html
      notfound.html
    partials/
      header.html
      footer.html
      breadcrumbs.html
      icons.html
      city-card.html
      city-blocks.html
      place-card.html
      gallery.html
      city-nav.html
      section-menu.html
  static/
    css/
      variables.css
      main.css
    js/
      city-filter.js
      section-highlight.js
    fonts/
      Inter-Regular.woff2
      Inter-SemiBold.woff2
  content/
    pages/
      home.md
      about.md
    cities/
      lisbon.md
      porto.md
      kyoto.md
      hanoi.md
      cape-town.md
    images/
      lisbon/ (hero.svg, gallery-1.svg ... gallery-4.svg)
      porto/ ...
      kyoto/ ...
      hanoi/ ...
      cape-town/ ...
  dist/   (generated, never edited by hand)
    index.html
    about/index.html
    cities/index.html
    cities/<slug>/index.html
    404.html
    static/css/, static/js/, static/fonts/
    images/<slug>/
```

## Content format
- Each city is one file: `content/cities/<slug>.md`. The slug is the file name, so the URL is `/cities/<slug>/`.
- Front matter is a block between two `---` lines, with one `key: value` per line.
- City front matter keys: `name`, `country`, `summary`, `best_season`, `trip_length`, `featured` (yes or no, optional), `hero` (`file | alt text`), `image_1` to `image_4` (`file | alt text`, at least `image_1` and `image_2`).
- The body has exactly eight `## ` sections in this fixed order: Why visit, When to go, Getting there, Getting around, Sights and neighborhoods, Food and specialties, Practical information, Short itineraries.
- Places are list items in the form `- Name | category | description`. Categories are `sights`, `food`, `transport`, and `practical`.
- Practical facts are list items in the Practical information section in the form `- Label: value`.
- Itineraries use `### ` subheadings followed by paragraphs.
- Home and about pages are `content/pages/home.md` and `content/pages/about.md`, with `title` and `summary` front matter and a Markdown body.

## Output and build flow
- `travelguides build` loads config, loads and validates content (collecting all errors), renders all pages, clears `dist/`, writes pages, copies `static/` and `content/images/` into `dist/`, checks internal links, and prints a summary.
- A build with any content error fails and writes nothing to `dist/`.

## Assumptions
- The site name is "Travel Guides" as a placeholder. The logo is a text wordmark using the site name.
- The site is in English. The `lang` config key allows changes later.
- Launch has five sample cities: Lisbon, Porto, Kyoto, Hanoi, and Cape Town. The owner can add more files without code changes.
- The target traveler is an English-speaking international visitor planning a trip of a few days to two weeks.
- Content is written by the owner. The implementer drafts sample text for every section and page until the owner provides final text.
- Images are placeholders in SVG until the owner provides licensed JPEG or WebP files. SVG is used only as an image asset, not as a source language.
- Hosting is a static file host or an owner-managed nginx server. The nginx configuration is kept on the server and is not part of the repository.
- The domain is a placeholder. The base path is `/`.
- The build runs manually or on commit. There is no scheduled job.
- Search is a client-side filter on the cities page only.
- Prev and next city links follow alphabetical order by city name and do not wrap around.
- Featured cities on the home page are those with `featured: yes`, sorted by name. If none are marked, the first three cities by name are shown.
- Region and country pages are not built. Country names are only used for grouping on the cities page. The route helpers leave room for `/regions/<slug>/` later.
- Prices and practical facts are approximate and updated by the owner.
- The font is Inter (SIL Open Font License). Its attribution is written in the footer credit line, so no extra license file is needed.
- No analytics, cookie banner, privacy consent flow, user accounts, comments, reviews, bookings, payments, or maps.
- Visitors use both mobile and desktop, so all layouts are responsive.
- One visual style only. No theming or dark mode.
- Colors meet WCAG AA contrast for text.
- Build output is deterministic: running the build twice produces identical files.

# Site foundation

## Story: Project foundation
definition: Create the Go module, the folder layout, and the program entry point so every later story compiles into one binary named `travelguides`.
aim: a Go module that builds without errors and has the folder layout from the file structure.
## @task_list
### task create go module
definition: Initialize module `travelguides` with the latest stable Go version. Require only `github.com/spf13/cobra` and `github.com/spf13/viper`. Create the directories `cmd`, `internal/config`, `internal/content`, `internal/markdown`, `internal/site`, `internal/render`, `internal/output`, `templates/pages`, `templates/partials`, `static/css`, `static/js`, `static/fonts`, `content/pages`, `content/cities`, and `content/images`.
### task define entry point
definition: File `main.go`. Package main. Interfaces: none. Structs: none. Function `main()` calls `cmd.Execute()` and exits with status 1 when it returns an error, printing the error to stderr.

## Story: Configuration and command line
definition: Provide the cobra commands `build` and `serve` and a viper configuration with defaults, environment variables, and flags, all validated before use.
aim: `travelguides build` and `travelguides serve` load the same validated configuration.
## @task_list
### task define config model
definition: File `internal/config/config.go`. Interfaces: none. Structs: `Config` with fields SiteName (`site-name`), Lang (`lang`), BasePath (`base-path`), CreditLine (`credit-line`), ContentDir (`content`), TemplatesDir (`templates`), StaticDir (`static`), OutDir (`out`), Port (`port`), each with a mapstructure tag. Functions: `SetDefaults(v *viper.Viper)` sets site-name to "Travel Guides", lang to "en", base-path to "/", credit-line to "Travel Guides, sample content, font Inter (OFL)", content to "content", templates to "templates", static to "static", out to "dist", port to 8080. `Load(v *viper.Viper) (Config, error)` unmarshals the values. Method `(c Config) Validate() error` checks that the content, templates, and static directories exist, that BasePath starts and ends with "/", that Lang is not empty, and that Port is between 1 and 65535. Returns all failures joined with `errors.Join`.
### task define root command
definition: File `cmd/root.go`. Interfaces: none. Structs: none. Variable `rootCmd` for the cobra root command named `travelguides`. Function `Execute() error`. Function `init()` registers persistent flags `--content`, `--templates`, `--static`, `--out`, `--site-name`, `--lang`, `--base-path`, and binds each to the viper key of the same name. Function `initConfig()` runs as the cobra initializer: it calls `config.SetDefaults`, sets the environment prefix to `TG`, enables `AutomaticEnv`, and sets the key replacer so `-` becomes `_`.
### task define build command
definition: File `cmd/build.go`. Interfaces: none. Structs: none. Variable `buildCmd`. Function `runBuild(cmd *cobra.Command, args []string) error`: loads and validates config with `config.Load` and `Validate`, loads content with `content.NewLoader(cfg.ContentDir).LoadAll()`, creates the template engine with `render.LoadEngine(cfg.TemplatesDir, render.FuncMap(cfg.BasePath))`, creates the builder with `site.NewBuilder(cfg, collection, engine, output.NewDiskWriter(cfg.OutDir))`, runs it, and prints the report to `cmd.OutOrStdout()`. Function `init()` adds the command to the root.
### task define serve command
definition: File `cmd/serve.go`. Interfaces: none. Structs: none. Variable `serveCmd` with flag `--port` bound to the viper key `port`. Function `runServe(cmd *cobra.Command, args []string) error` loads config, checks that the output directory exists, and starts `net/http` on the configured port. Function `serveHandler(root string, basePath string) http.Handler` wraps `http.FileServer(http.Dir(root))` and applies `http.StripPrefix` when BasePath is not "/". This command is for local preview only.

# Content source and validation

## Story: Content source and validation
definition: Read the Markdown files in the content folder, split front matter and sections, validate every rule from the content format, and report all errors with file and line.
aim: a complete content collection, or a full list of errors with file and line numbers.
## @task_list
### task define content model
definition: File `internal/content/model.go`. Interfaces: none. Structs: `Collection` with Cities `[]City` and Pages `map[string]Page`. `City` with Slug, Name, Country, Summary, BestSeason, TripLength (strings), Featured (bool), Hero (`Image`), Gallery (`[]Image`), Sections (`[]Section`). `Section` with ID, Title (strings) and Blocks (`[]Block`). `Block` with Kind (string: paragraph, heading, list, places, facts, image), Level (int), HTML (`template.HTML`), Places (`[]Place`), Facts (`[]Fact`), Image (`Image`). `Place` with Name, Category, Description. `Fact` with Label, Value. `Image` with Src, Alt, Srcset (strings). `Page` with Name, Title, Summary (strings) and Blocks (`[]Block`). `Category` with Key and Label. `SectionSpec` with ID and Title. `ContentError` with File (string), Line (int), Msg (string) and method `Error() string`. Package variables: `Categories` (sights, food, transport, practical) and `SectionSpecs` in the fixed order of the content format.
### task define front matter parser
definition: File `internal/content/frontmatter.go`. Interfaces: none. Structs: none. Function `splitDocument(file string, lines []markdown.Line) (map[string]string, []markdown.Line, error)`: the first line must be `---`, the front block ends at the next `---`, each non-empty line must contain a colon, keys are lowercased, duplicate keys are errors, and the remaining lines are returned as the body. Function `parseKeyValue(text string) (key string, value string, ok bool)` splits at the first colon and trims spaces.
### task define section parser
definition: File `internal/content/sections.go`. Interfaces: none. Structs: none. Function `parseSections(file string, body []markdown.Line) ([]Section, error)`: splits the body at `## ` headings, rejects text before the first heading, unknown headings, duplicates, missing sections, and out-of-order sections, then converts each chunk with `markdown.Parse` and `toBlocks`. Function `toBlocks(file string, sectionID string, blocks []markdown.Block) ([]Block, error)`: a list where every item contains ` | ` becomes a places block, a list in the practical-information section where every item contains `: ` becomes a facts block, other lists stay lists, paragraphs, headings, and images map to their kinds. Function `parsePlace(file string, line int, item string) (Place, error)` requires exactly three parts split by ` | ` and a known category. Function `parseFact(file string, line int, item string) (Fact, error)` splits at the first `: `.
### task define city construction
definition: File `internal/content/city.go`. Interfaces: none. Structs: none. Function `loadCity(file string, slug string, lines []markdown.Line, contentDir string) (City, error)` splits the document and builds the city. Function `newCity(file string, slug string, front map[string]string, body []markdown.Line, contentDir string) (City, error)` checks required keys name, country, summary, best_season, trip_length, hero, image_1, and image_2 with `requireKeys`, sets Featured with `parseFeatured`, collects `image_1` to `image_4` in order with `parseImageField` and `resolveImage`, requires 2 to 4 gallery images, and calls `parseSections`. Function `requireKeys(file string, front map[string]string, keys []string) []error`. Function `parseFeatured(value string) (bool, error)` accepts yes and no. Function `parseImageField(value string) (file string, alt string, err error)` splits at ` | ` and requires both parts.
### task define image resolution
definition: File `internal/content/images.go`. Interfaces: none. Structs: none. Function `resolveImage(contentDir string, slug string, file string, alt string) (Image, error)` checks that `content/images/<slug>/<file>` exists, requires an allowed extension (jpg, jpeg, png, webp, svg), requires non-empty alt text, sets Src to `images/<slug>/<file>`, and sets Srcset when both variants exist, using `variantName` for the `-800` and `-1600` files. Function `variantName(file string, width int) string` inserts `-<width>` before the extension.
### task define loader
definition: File `internal/content/loader.go`. Interfaces: none. Structs: `Loader` with field Dir (string). Functions: `NewLoader(contentDir string) Loader`; method `(l Loader) LoadAll() (Collection, error)` reads `cities/*.md` in sorted name order, derives each slug with `slugFromFile(name string) string` (lowercase, non-alphanumeric runes become hyphens, trim hyphens), reads `pages/home.md` and `pages/about.md` with `loadPage(file string, name string, lines []markdown.Line) (Page, error)`, collects all errors with `errors.Join`, checks that slugs are unique and that at least one city exists, and sorts cities by Name with `sort.SliceStable`. Function `readLines(path string) ([]markdown.Line, error)` uses `bufio.Scanner` and records line numbers starting at 1.

## Story: Markdown subset renderer
definition: Write a standard-library parser for the small Markdown subset used in content. It produces typed blocks and escaped inline HTML.
aim: content lines become typed blocks with safe inline HTML.
## @task_list
### task define block parser
definition: File `internal/markdown/parse.go`. Interfaces: none. Structs: `Line` with Num (int) and Text (string). `Block` with Kind (string: heading, paragraph, list, image), Level (int), Line (int), Text (string), Items (`[]Item`), Src (string), Alt (string). `Item` with Line (int) and Text (string). Function `Parse(lines []Line) []Block` is a line state machine: a blank line ends the current paragraph or list, `## ` and `### ` lines become headings with their level, `- ` lines add list items, `![alt](src)` lines become image blocks, and other text joins into paragraphs with single spaces. Helper functions: `headingLevel(text string) (level int, title string, ok bool)`, `listItem(text string) (item string, ok bool)`, `imageLine(text string) (alt string, src string, ok bool)`.
### task define inline renderer
definition: File `internal/markdown/inline.go`. Interfaces: none. Structs: none. Package variables: `boldPattern` and `linkPattern` as `regexp.Regexp`. Function `Inline(text string) string` matches the patterns on the raw text, escapes every literal and link-text piece with `html.EscapeString`, renders `**bold**` as `strong`, and renders `[text](href)` as an anchor only when href starts with "/" or "https://". External links get `rel="noopener"`. Other link syntax is kept as escaped text. Function `safeHref(href string) bool` performs the check.

# Site model, routing, and page data

## Story: Site model, routing, and page data
definition: Build the routes, navigation, country grouping, neighbor links, and the view model for each page. All paths are fixed at build time.
aim: every page has a complete, typed data structure ready for the templates.
## @task_list
### task define routes
definition: File `internal/site/routes.go`. Interfaces: none. Structs: `Routes` with BasePath (string). Functions: `NewRoutes(basePath string) Routes`; methods `Home() string` ("/"), `Cities() string` ("/cities/"), `City(slug string) string` ("/cities/<slug>/"), `About() string` ("/about/"), `NotFound() string` ("/404.html"), `Asset(path string) string`, and `Image(path string) string`. Each applies the base path prefix to the path.
### task define navigation helpers
definition: File `internal/site/navigation.go`. Interfaces: none. Structs: `NavItem` (Label, URL string; Active bool), `Crumb` (Label, URL string), `CityLink` (Name, Country, Summary, Slug, URL string), `CountryGroup` (Country string; Cities `[]CityLink`), `Neighbors` (Prev and Next as `*CityLink`), `SectionLink` (ID, Title string). Functions: `mainNav(routes Routes, active string) []NavItem` for the keys home, cities, about; `cityLinks(routes Routes, cities []content.City) []CityLink`; `groupByCountry(links []CityLink) []CountryGroup` sorts countries and cities by name; `neighborsOf(links []CityLink, slug string) Neighbors` returns the previous and next link with no wrap-around; `sectionLinks(city content.City) []SectionLink`; `featuredLinks(routes Routes, cities []content.City) []CityLink` returns featured cities, or the first three by name when none are featured.
### task define page view models
definition: File `internal/site/pages.go`. Interfaces: none. Structs: `PageBase` (Lang, SiteName, CreditLine, Title, Description string; Nav `[]NavItem`; Crumbs `[]Crumb`; Routes `Routes`). `HomeData` embeds PageBase and adds Intro (`content.Page`), Featured (`[]CityLink`), and CitiesURL (string). `CitiesData` embeds PageBase and adds Groups (`[]CountryGroup`) and Total (int). `CityData` embeds PageBase and adds City (`content.City`), Menu (`[]SectionLink`), Neighbors (`Neighbors`), and CitiesURL (string). `AboutData` embeds PageBase and adds Page (`content.Page`). `NotFoundData` embeds PageBase. Functions: `newPageBase(cfg config.Config, routes Routes, active string, title string, description string, crumbs []Crumb) PageBase`; `NewHomeData(cfg config.Config, c content.Collection) HomeData`; `NewCitiesData(cfg config.Config, c content.Collection) CitiesData`; `NewCityData(cfg config.Config, c content.Collection, city content.City) CityData` with the title `<name> | <site name>`; `NewAboutData(cfg config.Config, c content.Collection) AboutData`; `NewNotFoundData(cfg config.Config) NotFoundData`.

# Templates and HTML pages

## Story: Templates and HTML pages
definition: Build the html/template engine, the base layout, the partials, and the five page templates. Every page is semantic, has one h1, and has keyboard and screen reader support.
aim: each page renders from its view model into valid, accessible HTML.
## @task_list
### task define render engine
definition: File `internal/render/engine.go`. Interfaces: none. Structs: `Engine` with pages (`map[string]*template.Template`). Functions: `LoadEngine(dir string, funcs template.FuncMap) (Engine, error)` parses `base.html`, every partial, and each page in `pages/` into a separate template set keyed by file name without extension; `(e Engine) Execute(name string, data any) ([]byte, error)` executes the `base` template of that set; `FuncMap(basePath string) template.FuncMap` provides `url` (adds the base path), `html` (returns `template.HTML`), and `join`.
### task write base layout and shared partials
definition: File `templates/base.html` defines the HTML document: lang attribute, title, meta description, viewport, the `variables.css` link before `main.css`, a preload of the Regular font, a skip link to `#main`, the header, the main element with the `content` block, the footer, and a `scripts` block at the end of the body. File `templates/partials/header.html` has the wordmark link to home and the main nav with `aria-current="page"` on the active item. File `templates/partials/footer.html` has the site name, the main links, and the credit line. File `templates/partials/breadcrumbs.html` is a nav with aria-label "Breadcrumb" and an ordered list.
### task write home, about, and not-found pages
definition: File `templates/pages/home.html` renders the intro blocks, a list of featured city cards using the city-card partial, and a link to the cities page. File `templates/pages/about.html` renders the title and blocks. File `templates/pages/notfound.html` renders a heading, a short message, and a link to home.
### task write cities index page
definition: File `templates/pages/cities.html` has breadcrumbs, one h1, a label for the filter input ("Filter cities"), a text input with `type="search"`, a live region with `aria-live="polite"` for the match count, one section per country with an h2 and a list of city cards, and a hidden empty-state paragraph.
### task write city page
definition: File `templates/pages/city.html` has breadcrumbs, a header with the hero figure (using the gallery partial's image markup), the h1 name, the summary, a facts row with best season and trip length, a section menu (`details` with the `summary` "Sections" and a nav list of anchor links), one `section` per city section with an h2 whose id is the section ID, the city-blocks partial inside each section, the gallery partial, and the city-nav partial at the bottom.
### task write block and card partials
definition: File `templates/partials/city-blocks.html` renders a block by Kind: paragraph as `p`, heading as `h3`, list as `ul`, places as a list of place cards, facts as a `dl`, and image as a `figure`. File `templates/partials/place-card.html` renders the name, the category label with its icon, and the description. File `templates/partials/city-card.html` is a link with the name, country, and summary. File `templates/partials/gallery.html` renders a figure with an `img` element, `loading="lazy"`, width, height, alt text, and `srcset` when present. File `templates/partials/city-nav.html` renders previous and next links. File `templates/partials/section-menu.html` renders the anchor links for the section menu.
### task write icons partial
definition: File `templates/partials/icons.html` defines named templates `icon-sights`, `icon-food`, `icon-transport`, `icon-practical`, and `icon-arrow` as inline SVG with `aria-hidden="true"` and `focusable="false"`. Icons are drawn with simple flat shapes and use `currentColor`.

# Styling

## Story: Styling
definition: Write the pure CSS for the flat, minimal design. One file defines all variables and one file uses them. Only media queries use literal values.
aim: the design matches the brief and meets WCAG AA contrast.
## @task_list
### task define variables file
definition: File `static/css/variables.css` contains only `:root` custom properties. Colors: `--color-background` (#faf8f5), `--color-surface` (#ffffff), `--color-text` (#1f2933), `--color-text-muted` (#4b5563), `--color-primary` (#1d5c8a), `--color-primary-strong` (#154566), `--color-accent` (#e07a2e, used for fills, highlights, and button backgrounds, never for body text), `--color-accent-text` (#9a4510, used for links and text accents), `--color-on-accent` (#1f2933), `--color-border` (#d6dbe1), `--color-focus` (#1d5c8a). Fonts: `--font-family` (Inter, system-ui, sans-serif), `--font-weight-regular` (400), `--font-weight-semibold` (600). Sizes: `--font-size-sm` (0.875rem), `--font-size-base` (1.0625rem), `--font-size-md` (1.25rem), `--font-size-lg` (1.5rem), `--font-size-xl` (2rem), `--font-size-2xl` (2.5rem), `--line-height-body` (1.6), `--line-height-heading` (1.2). Spacing: `--space-1` (0.25rem) to `--space-8` (4rem) in steps of 0.25, 0.5, 0.75, 1, 1.5, 2, 3, 4 rem. Layout: `--content-max` (72rem), `--reading-max` (42rem), `--menu-width` (14rem), `--header-height` (4rem), `--card-min-width` (16rem), `--anchor-offset` (5rem). Other: `--radius-sm` (0.25rem), `--radius-md` (0.5rem), `--border-width` (1px).
### task write base and typography styles
definition: File `static/css/main.css` begins with the `@font-face` rules for Inter Regular and SemiBold using `font-display: swap`, then a box-sizing reset, body styles using the variables, heading styles, link styles (`--color-accent-text` with an underline), `:focus-visible` outlines using `--color-focus`, the skip link hidden until focused, and a `.container` with `--content-max` and `--space-5` side padding.
### task write layout components
definition: In `main.css`, style the header (wordmark, nav with `aria-current` underline), the footer, breadcrumbs, the city card grid using `repeat(auto-fill, minmax(var(--card-min-width), 1fr))`, buttons and button-like links (background `--color-accent`, text `--color-on-accent`, hover `--color-primary-strong` border), the hero figure, the gallery grid, and the facts row.
### task write city page styles
definition: In `main.css`, the city page uses a two-column grid at and above the literal breakpoint `56rem`: the section menu is a sticky aside at `top: var(--space-5)` with width `--menu-width`, and the main column uses `--reading-max`. Below the breakpoint the section menu is a `details` element, its summary is visible, and it is collapsed by default. Above the breakpoint the summary is hidden. Section headings use `scroll-margin-top: var(--anchor-offset)`. Place cards use a flat layout with a border of `--color-border`. Facts use a definition list with semibold terms. Prev and next links sit side by side.
### task write responsive and motion rules
definition: In `main.css`, the layout works from 360px width upward with no horizontal scrolling. Images use `max-width: 100%` and `height: auto`. The page has no transitions or animations, and any transition added later is disabled under `prefers-reduced-motion: reduce`.

# Client-side behavior

## Story: Client-side behavior
definition: Write two small vanilla JS files, each loaded only on the page that uses it. Every page stays fully usable without JS.
aim: the city filter and the section highlight work, and the pages work without them.
## @task_list
### task write city filter script
definition: File `static/js/city-filter.js`, loaded with `defer` on the cities page only. It wraps its code in an IIFE. On the `input` event of the filter field it lowercases and trims the query, compares it with the `data-search` attribute of each `.city-card`, sets the `hidden` attribute on non-matching items, hides country groups that have no visible cards, and writes "N cities match" into the live region. An empty query shows all cards. Without JS the full list is visible.
### task write section highlight script
definition: File `static/js/section-highlight.js`, loaded with `defer` on the city page only. It uses `IntersectionObserver` on the section h2 elements to set `aria-current="true"` on the matching menu link and remove it from the others. It checks `matchMedia("(min-width: 56rem)")`: on wide screens it sets the section menu `details` to `open` and keeps it open, updating on `change` events. On narrow screens the user controls the menu. If `IntersectionObserver` is missing, the script does nothing.

# Assets, fonts, and images

## Story: Assets, fonts, and images
definition: Provide self-hosted fonts, placeholder images, and the copy step that moves static files and content images into the output folder.
aim: `dist/` contains every referenced asset and makes no external requests.
## @task_list
### task add font files
definition: Add `static/fonts/Inter-Regular.woff2` and `static/fonts/Inter-SemiBold.woff2` from the Inter release under the SIL Open Font License. The `@font-face` rules and the Regular preload are set in `base.html` and `main.css`. The license credit is in the footer credit line.
### task write copy step
definition: File `internal/output/copy.go`. Interfaces: none. Structs: none. Function `CopyTree(srcDir string, dstDir string) (int, error)` walks the source tree with `filepath.WalkDir`, copies every regular file with its relative path, skips hidden files, creates directories with mode 0o755, writes files with mode 0o644, and returns the number of files copied. It is used for `static` to `dist/static` and for `content/images` to `dist/images`.
### task add placeholder images
definition: For each of the five sample cities, add `hero.svg` and `gallery-1.svg` to `gallery-4.svg` in `content/images/<slug>/`. Each file is a flat SVG with the city's accent color, a simple shape, and no text. The owner replaces these with licensed JPEG or WebP files keeping the same names. The `-800` and `-1600` variants are optional.
### task verify no external requests
definition: Confirm that no template, CSS file, or JS file references a URL outside the site. The only external link is the optional `https://` link allowed by the inline renderer, and it is marked `rel="noopener"`.

# Build pipeline and output

## Story: Build pipeline and output
definition: Write the output writer and the builder that clears `dist/`, renders all pages, copies assets, checks links, and reports the result.
aim: `travelguides build` creates `dist/` from scratch in a deterministic way.
## @task_list
### task write disk output writer
definition: File `internal/output/disk.go`. Interfaces: none. Structs: `DiskWriter` with Root (string). Functions: `NewDiskWriter(root string) DiskWriter`; method `(w DiskWriter) Reset() error` removes and recreates the root; method `(w DiskWriter) WritePage(urlPath string, data []byte) error` maps the URL with `PageFile(urlPath string) string` (a path ending in "/" gets `index.html`, a path ending in `.html` is kept), checks with `filepath.Clean` that the result stays inside the root, creates the directories, and writes the file. Function `PageFile(urlPath string) string` performs the mapping.
### task write builder
definition: File `internal/site/build.go`. Interfaces: `PageWriter` with `Reset() error` and `WritePage(urlPath string, data []byte) error`; `Renderer` with `Execute(name string, data any) ([]byte, error)`. Structs: `Builder` with cfg (`config.Config`), collection (`content.Collection`), renderer (`Renderer`), writer (`PageWriter`). `Report` with Pages, Assets, and Images (int). Functions: `NewBuilder(cfg config.Config, c content.Collection, r Renderer, w PageWriter) Builder`; method `(b Builder) Run() (Report, error)` resets the writer, renders all pages, copies `static` and `content/images` through `output.CopyTree`, runs `output.CheckLinks`, and returns the report; method `(b Builder) renderPages() (int, error)` renders home, cities, every city in sorted order, about, and not-found; method `(b Builder) renderPage(name string, urlPath string, data any) error` renders one page through the renderer and writes it.
### task write link check
definition: File `internal/output/check.go`. Interfaces: none. Structs: none. Function `CheckLinks(root string) error` scans every generated HTML file with `regexp` for `href` and `src` values that start with "/", maps each internal path to a file with `PageFile` or the static path, and returns all missing targets joined with `errors.Join`. External and anchor-only links are skipped.
### task write build summary
definition: In `cmd/build.go`, print the number of pages, assets, and images, the output path, and the build time. On any error the command prints the joined errors and exits with status 1 without changing `dist/`, which is achieved by building into a temporary folder and replacing `dist/` only on success.

# Sample content

## Story: Sample content
definition: Provide the sample text that the owner replaces later, following the content format exactly.
aim: the build passes with five cities and two pages.
## @task_list
### task write home and about pages
definition: File `content/pages/home.md` has front matter `title: Travel Guides` and `summary` with one sentence, and a body with two short paragraphs introducing the site and how to use it. File `content/pages/about.md` has front matter `title: About` and `summary`, and a body with three short paragraphs: what the site is, that the guides are sample text, and how the owner updates the content.
### task write city guides
definition: Create `lisbon.md`, `porto.md`, `kyoto.md`, `hanoi.md`, and `cape-town.md` in `content/cities/`. Each has the front matter keys in the content format. Featured is yes for Lisbon, Kyoto, and Cape Town. Each file has the eight sections in the fixed order, with one or two paragraphs in each, three to four places in Sights and neighborhoods and in Food and specialties, three to five practical facts in Practical information, and two itineraries with `###` subheadings in Short itineraries.
### task run content validation
definition: Run `travelguides build` against the sample content. Fix every reported error in the content files until the build passes. The owner receives the same validation messages when editing content.

# Preview, deployment, and quality checks

## Story: Preview, deployment, and quality checks
definition: Run the local preview, prepare the nginx static hosting, and verify accessibility, responsive layout, and deterministic output.
aim: the site is verified for mobile and desktop, served as static files, and built the same way every time.
## @task_list
### task verify local preview
definition: Run `travelguides build` and then `travelguides serve`. Open each route: `/`, `/cities/`, every `/cities/<slug>/`, `/about/`, and an unknown path that shows the not-found page. Check that the base path option works when set to a sub-path.
### task define nginx hosting
definition: Point the nginx `root` to the `dist/` folder, set `index index.html`, use `try_files $uri $uri/ =404`, and set `error_page 404 /404.html`. The nginx configuration stays on the server and is not part of the repository.
### task run accessibility checks
definition: Check the contrast of every text and background pair in `variables.css`, including `--color-accent-text` on `--color-background`, `--color-text` on `--color-surface`, and `--color-on-accent` on `--color-accent`, and confirm each is at least 4.5:1. Confirm that each page has one h1, a skip link, labeled filter input, visible focus, keyboard access to the section menu, and `aria-current` on the active nav and section links.
### task run responsive checks
definition: Check layouts at 360px, 768px, and 1280px widths. At 360px and 768px the section menu is collapsible and no page scrolls horizontally. At 1280px the section menu is a sticky aside and always visible. Check that images scale and that the cards wrap correctly.
### task run tests and determinism check
definition: Run `go test ./...` and confirm all tests pass. Run the build twice in a row and compare the two `dist/` trees file by file. Both runs must match exactly.