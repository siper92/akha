I wrote the six partials for this task. Nothing else was changed. The rendering has not been run, since commands can't be run here.

**Files created**

- `templates/partials/city-blocks.html`: defines `city-blocks`, which takes a `[]Block` and renders each block by Kind. Paragraphs become `p`, headings become `h3`, lists become `ul`, places become a `ul` of place cards, facts become a `dl`, and images reuse the `gallery` partial.
- `templates/partials/place-card.html`: defines `place-card` as an `li` with the name, the category icon and label, and the description.
- `templates/partials/city-card.html`: defines `city-card` as an `a` with the name, country, and summary. It uses the `URL` from the view model and sets `data-search` for the filter.
- `templates/partials/gallery.html`: defines `gallery` as a `figure` with an `img` that has `loading="lazy"`, `alt`, and `srcset` when present.
- `templates/partials/city-nav.html`: defines `city-nav` with previous and next links. It takes a `Neighbors` value and renders nothing when both are nil.
- `templates/partials/section-menu.html`: defines `section-menu` as a list of anchor links to the section IDs. The city page wraps it in the `details` and `nav` elements.

**Deviations and open issues**

1. **No width or height on the image.** The task asks `gallery` to output `width` and `height`, but `content.Image` has only `Src`, `Alt`, and `Srcset`. I left them out rather than hardcode values. Adding dimensions to `Image` (for example from the SVG viewBox or owner-supplied files) would need a change to the content model and image resolution.
2. **`srcset` will break.** `resolveImage` builds `Srcset` from relative paths without the base path. The template prints it unchanged, so the browser resolves it relative to the current page and gets a wrong URL. `Src` is fine because it goes through `url`. The fix belongs in the image or render code, for example a `srcset` function in the FuncMap that applies the base path to each candidate.
3. **Category labels are literal text.** `place-card` writes "Sights", "Food", "Transport", and "Practical" directly. The labels in `content.Categories` are the source of truth, and the template cannot read them without a new function.
4. **Assumptions about other tasks.**
   - For a `list` block, `Block.HTML` must contain the rendered `<li>` items, because the model has no `Items` field.
   - Headings always render as `h3`, and `Level` is ignored.
   - The cities page must wrap each `city-card` in an `li`. The filter script must hide that `li`, not only the link, and must lowercase `data-search` before comparing, since the template cannot lowercase it.
5. **Icons are not written yet.** `place-card` calls `icon-sights`, `icon-food`, `icon-transport`, and `icon-practical`. Those are defined in the icons partial task, so place cards will fail to render until that task is done.