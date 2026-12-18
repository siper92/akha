I wrote `internal/render/engine.go`. I could not compile it because commands can't be run, so I checked it by reading it.

**Files changed**
- `internal/render/engine.go` (created): the template engine.
  - `Engine` holds one template set per page.
  - `LoadEngine(dir, funcs)` reads `base.html`, every `.html` file in `partials/`, and every `.html` file in `pages/`. It builds a separate set for each page and collects all read and parse errors with `errors.Join`.
  - `Execute(name, data)` runs the `base` template of the named page set and returns the HTML bytes. An unknown page name is an error.
  - `FuncMap(basePath)` provides `url`, which joins the base path with an internal path, `html`, which returns `template.HTML`, and `join`, which joins a `[]string` with a separator.

**Conventions the next templates must follow**
- Partials and pages are named by file name without extension. The base layout uses `{{template "header" .}}`, not `"header.html"`.
- `base.html` is parsed under the name `base`, and `Execute` runs that name.
- Each page file must define a `content` block that `base.html` shows with `{{block "content" .}}`. A page may define a `scripts` block for its JS file.
- The `icons.html` named templates (`icon-sights` and so on) work with this scheme because they are defined with `{{define}}`.

**Notes**
- The `html` function overrides the built-in `html` function of `text/template`. The plan asks for this name, and user functions take precedence over built-ins.
- Loading is deterministic because `os.ReadDir` returns entries sorted by name.