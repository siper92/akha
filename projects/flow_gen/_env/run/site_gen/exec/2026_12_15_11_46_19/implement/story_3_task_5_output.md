I created `internal/content/images.go`. It is the only file changed in this task.

**Files**

- **Created: `internal/content/images.go`**. Contains `resolveImage`, `checkImageFile`, `srcsetFor`, and `variantName`.
  - `resolveImage(contentDir, slug, file, alt)` rejects file names with path separators, checks the extension (jpg, jpeg, png, webp, svg, case-insensitive), requires non-empty alt text, and checks that `content/images/<slug>/<file>` exists and is not a folder. It sets `Src` to `images/<slug>/<file>` and sets `Srcset` only when both variants exist.
  - `variantName(file, width)` inserts `-<width>` before the extension, so `hero.jpg` becomes `hero-800.jpg`.
  - The `Srcset` value is `images/<slug>/<name>-800.<ext> 800w, images/<slug>/<name>-1600.<ext> 1600w`.

**Notes for the owner and later tasks**

- Errors are `ContentError` values whose `File` is the image path (for example `images/lisbon/hero.jpg`), not the city file that references it. The signature `resolveImage(contentDir, slug, file, alt)` has no file or line parameter, so `city.go` cannot add them. Fixing this needs a change to the signature.
- `Src` and the `srcset` paths are relative to the content root and do not include the base path. The gallery and hero templates must apply the `url` function to them so the site works under a sub-path.
- I have not compiled or run this code, because commands cannot be run in this environment.