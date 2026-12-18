I created the four shared template files. Nothing existed before, so all four are new. I did not change any other file.

**Created:**
- `templates/base.html`: defines the named `base` template that the engine executes. It sets the `lang` attribute, charset, viewport, title, meta description, and `variables.css` before `main.css`. It also preloads the Regular font, adds a skip link to `#main`, and wraps the `content` block in `<main id="main">`. The `header` and `footer` partials are included around it, and the `scripts` block sits at the end of the body.
- `templates/partials/header.html`: defines `header`. It has the wordmark link to home and the main nav, with `aria-current="page"` on the active item.
- `templates/partials/footer.html`: defines `footer`. It has the site name, the main links, and the credit line.
- `templates/partials/breadcrumbs.html`: defines `breadcrumbs`. It is a `nav` with `aria-label="Breadcrumb"` containing an ordered list.

**Conventions the view models must follow:**
- Breadcrumbs: a crumb with an empty `URL` renders as the current page (`<span aria-current="page">`). The view model must leave the last crumb's `URL` empty.
- Stylesheet and font paths use the `url` FuncMap helper with a leading slash, such as `url "/static/css/main.css"`, so the base path is applied.
- Titles are used as given. `NewCityData` supplies `<name> | <site name>`, and the other view models should supply their own complete titles.