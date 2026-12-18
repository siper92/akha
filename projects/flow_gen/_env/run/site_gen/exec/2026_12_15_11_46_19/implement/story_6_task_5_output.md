I wrote `templates/pages/city.html`. It is the only file changed for this task.

**Created**
- `templates/pages/city.html`: the city page template. It defines the `content` block and the `scripts` block, which loads `/static/js/section-highlight.js` with `defer`. The page contains:
  - breadcrumbs, using the same `{{template "breadcrumbs" .}}` call as the cities page;
  - a header with the hero through the `gallery` partial, the h1 name, the summary, and a facts row with best season and trip length;
  - a section menu: an `aside` containing a `details` element with the `Sections` summary and a `nav` that renders the `section-menu` partial;
  - one `section` per city section, with the `h2` id set to the section ID and each block rendered through `city-blocks`;
  - a gallery section that renders each gallery image through the `gallery` partial;
  - the `city-nav` partial at the bottom.

**Partial contracts this page assumes.** The partials are not written yet, so these must match when they are:
- `breadcrumbs` receives `.` and reads `.Crumbs`.
- `city-blocks` receives one `Block` per call.
- `gallery` receives one `Image` per call. The hero and each gallery item use it.
- `section-menu` receives `.Menu` and renders only `li` items with anchor links. The page already provides the `ul` wrapper.
- `city-nav` receives `.Neighbors`.

**Open point.** The `details` menu has no `open` attribute, so it is collapsed on narrow screens as the plan requires. On wide screens, the summary is hidden by CSS and the menu opens only if `section-highlight.js` runs. Without JS, the section menu on wide screens will not be visible. The CSS task or the template should resolve this. I did not change the markup to avoid breaking the narrow-screen collapse.