I created `internal/content/frontmatter.go`. This is the only file changed.

**Created**
- `internal/content/frontmatter.go`: contains two functions.
  - `splitDocument(file, lines)` checks that the first line is `---` and that the front block closes with a later `---`. Every non-empty line in the block must be `key: value`. Keys are lowercased, and duplicate or empty keys are errors. The remaining lines are returned as the body. All errors are collected with `errors.Join`, and each one is a `ContentError` with the file and line number. An empty file, a missing opening `---`, or an unclosed block is reported with the line of the opening delimiter.
  - `parseKeyValue(text)` splits at the first colon and trims spaces around the key and value. It returns `ok=false` when there is no colon.

**Dependencies not yet in place**
- `internal/markdown` is still an empty directory. The file imports `travelguides/internal/markdown` for `markdown.Line` (with `Num` and `Text`), so the package won't compile until the markdown parser task defines that type.
- `frontmatter_test.go` is not part of this task, so I did not write it.