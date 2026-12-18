The module and folder layout are in place. I wrote `go.mod` and created the 15 directories. Nothing was compiled, since commands can't be run here.

**Created files**
- `go.mod`: declares module `travelguides` with `go 1.24` and requires only `github.com/spf13/cobra v1.8.1` and `github.com/spf13/viper v1.19.0`.

**Created directories** (empty, since the tools only create folders and files)
- `cmd`
- `internal/config`, `internal/content`, `internal/markdown`, `internal/site`, `internal/render`, `internal/output`
- `templates/pages`, `templates/partials`
- `static/css`, `static/js`, `static/fonts`
- `content/pages`, `content/cities`, `content/images`

**Notes**
- **Go version:** the plan says "latest stable (assumed)", so I used 1.24. Change the `go` line if a newer release should be the baseline.
- **Versions:** the cobra and viper versions are pinned to releases I know exist. Check them against the current releases when you run `go mod tidy`.
- **go.sum and indirect dependencies:** I did not write `go.sum` or the indirect requirements. They are generated checksums and dependency lists, and they can't be produced reliably by hand. Running `go mod tidy` creates them. Until then, `go build` will fail on missing checksums.