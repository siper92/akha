I added `internal/markdown/inline.go`. I did not change `parse.go`, and I could not compile or run tests because commands can't be run here.

**Files**

- **Created: `internal/markdown/inline.go`**. Package `markdown` with:
  - `boldPattern` and `linkPattern` as package-level `regexp` values.
  - `Inline(text string) string`, which splits the text at link matches. Literal text and link text go through `html.EscapeString`. `**bold**` in the plain text becomes `<strong>`. `[text](href)` becomes an anchor when `safeHref` accepts the href, and external `https://` links get `rel="noopener"`. Any other link syntax is output as escaped text.
  - `renderBold`, a helper that applies the bold rule to a plain-text segment.
  - `safeHref(href string) bool`.

**Deviations from the task text**

- `safeHref` also rejects `//host` and `/\host`. These start with `/`, so the literal rule would accept them, but browsers treat them as external links.
- Bold is not applied inside link text. Link text is escaped only, which keeps the link and bold rules separate.