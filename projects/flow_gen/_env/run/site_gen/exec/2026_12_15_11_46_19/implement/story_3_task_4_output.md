I created `internal/content/city.go`. I did not change any other file.

**Created**
- `internal/content/city.go`: builds one `City` from a content file.
  - `loadCity` splits the document and calls `newCity`. If the front matter is never closed, it returns only that error, because the body can't be located. Otherwise it joins the front matter errors with the city errors.
  - `newCity` runs `requireKeys` for the eight required keys, parses `featured`, resolves `hero` and the gallery, checks the gallery count, and calls `parseSections`. It returns an empty `City` if any error occurred.
  - `requireKeys` reports missing or empty keys.
  - `parseFeatured` accepts `yes` and `no`. An absent or empty value counts as `no`, because the key is optional.
  - `parseImageField` splits at ` | ` and requires both parts. It also rejects file names that contain a slash or backslash, so an image can't point outside the city's image folder.
  - `cityImage` combines the parse and `resolveImage`.
  - `collectGallery` reads `image_1` to `image_4` in order. A set key after an empty one is an error.

**Notes**
- The package won't compile yet. `city.go` calls `resolveImage`, which belongs to the `images.go` task, and it uses the `markdown` types, which the markdown package task has to provide. `sections.go` also depends on that package.
- Errors from `requireKeys`, `parseFeatured`, and the gallery have line 0 and show only the file name. The front matter map has no line numbers, and the signatures in the task don't pass them. Adding line numbers would need a change to the signatures or to `splitDocument`. Errors from `parseSections` and `splitDocument` do have line numbers.
- The gallery count check reports a message when fewer than two images are found. If `image_2` is missing, the owner sees both the missing-key error and the count error.
- `resolveImage` errors are returned unchanged. Its implementation should include the file path in its messages.
- I did not write tests for this task.