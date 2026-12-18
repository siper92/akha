I wrote the three page templates: `home.html`, `about.html`, and `notfound.html`. Nothing else was changed.

## Files

- **`templates/pages/home.html`** (created): Defines the `content` block. It renders the home title as the single h1, then each intro block through the `city-blocks` partial. A "Featured cities" section lists the featured cards in a `ul` using the `city-card` partial, with an "All cities" button link to `.CitiesURL`.
- **`templates/pages/about.html`** (created): Defines the `content` block. It renders `.Page.Title` as the h1, then each block through `city-blocks`.
- **`templates/pages/notfound.html`** (created): Defines the `content` block. It has an h1 "Page not found", a short message, and a button link back to `.Routes.Home`.

## Notes

- These templates call `city-blocks` and `city-card`, which are written in later tasks and do not exist yet. Rendering any page fails until those partials are added.
- The pages use the `content` block from `base.html` and do not define `scripts`, since they need no JS.
- I did not add breadcrumbs to the about page, because the task only asks for the title and blocks.