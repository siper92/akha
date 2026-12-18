I created `internal/content/loader.go`. I did not change any other file.

**Created**
- `internal/content/loader.go`: the `Loader` type with `Dir`, `NewLoader`, and `LoadAll`.
  - `LoadAll` reads `cities/*.md` in file name order and `pages/home.md` and `pages/about.md`. It collects errors from every file with `errors.Join`, then sorts cities by name with `sort.SliceStable`.
  - City files are checked for a non-empty slug, a unique slug, and valid content through the existing `loadCity`. If there are no city files at all, it reports one error.
  - `slugFromFile` removes the `.md` extension, lowercases the name, turns each non-alphanumeric rune into a hyphen, and trims hyphens.
  - `readLines` uses `bufio.Scanner`, numbers lines from 1, and removes a byte order mark on line 1.
  - `loadPage` checks `title` and `summary` and requires a non-empty body. The plan doesn't name a file for it, so I put it here, next to its only caller.
  - A missing file gets the message "file not found". Other read errors keep their detail.

**Not yet compiling**
The `content` package imports `travelguides/internal/markdown`, which is still empty. It needs `Line`, `Block`, `Item`, `Parse`, and `Inline` before anything in `internal/content` builds. That is the next task in the markdown story.

**Choices to review**
- The slug uses ASCII letters and digits only, so a file named "São Paulo.md" becomes `s-o-paulo`. This keeps URLs and image folder names predictable. Tell me if you want Unicode letters kept.
- Consecutive non-alphanumeric characters are not collapsed, so `a__b` becomes `a--b`. This follows the plan's rule literally.