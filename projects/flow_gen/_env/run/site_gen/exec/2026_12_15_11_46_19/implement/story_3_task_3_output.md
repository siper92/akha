I wrote `internal/content/sections.go`, the section parser for the content story. Nothing else was changed.

## Files

- **Created: `internal/content/sections.go`**. Contains `parseSections`, `toBlocks`, `parsePlace`, and `parseFact`, plus small helpers (`splitSections`, `sectionTitle`, `specIndex`, `listBlock`, `placesBlock`, `factsBlock`, `plainList`, `categoryKnown`, `categoryKeys`).
  - `parseSections` splits the body at `## ` headings and reports every problem with its line number: text before the first heading, unknown headings, duplicates, out-of-order sections, and missing sections. Missing sections use line 0, which means the whole file.
  - `toBlocks` maps paragraphs, headings, and images to their kinds. Lists become `places`, `facts` (practical section only), or plain `list` blocks.
  - `parsePlace` requires three parts split by ` | `, non-empty name and description, and a known category key.
  - `parseFact` splits at the first `: ` and requires a non-empty label and value.

## Dependencies

- The file imports `travelguides/internal/markdown`, which is still empty. It uses `markdown.Line`, `markdown.Block`, `markdown.Item`, `markdown.Parse`, and `markdown.Inline`. The package does not compile until the Markdown story is written.
- The `sections_test.go` file belongs to a later task and was not written.

## Choices the spec left open

- **Mixed lists are errors.** A list where some items contain ` | ` but not all is reported, instead of silently rendering as plain text. The same applies to ` : ` items in the practical section. The spec's "every item" rule alone would hide these mistakes.
- **Plain list HTML.** The content `Block` has no items field, so a plain list's `HTML` holds the `<li>` elements, built from `markdown.Inline`. The `city-blocks` partial wraps them in a `ul`.
- **Partial results on error.** When errors occur, `parseSections` still returns the sections it built, along with the joined error. Callers must check the error before using the sections.
- **Stricter checks on fields.** Empty place names, place descriptions, and fact labels or values are errors. Category keys match exactly and are case-sensitive.
- **Unknown block kinds** from the Markdown parser are reported as errors rather than dropped.