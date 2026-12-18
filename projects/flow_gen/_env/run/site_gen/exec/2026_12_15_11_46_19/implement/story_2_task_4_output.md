## Files

**Created**

- `cmd/serve.go`: defines the `serve` command with a `--port` flag (default 8080) bound to the viper key `port`. `runServe` loads and validates the shared config, checks that the output directory exists, and starts `net/http` on `localhost` at the configured port. `serveHandler(root, basePath)` wraps `http.FileServer(http.Dir(root))`. When the base path is not `/`, it applies `http.StripPrefix` with the trailing slash trimmed, so `/sub` and `/sub/` both map to the site root.

No other files were changed. `cmd/root.go` and `cmd/build.go` already had what this task needs.

## Notes

- The preview listens on `localhost` only, since it is a local tool. The task did not specify a host.
- `serve` runs the same validation as `build`, so it also requires the content, templates, and static directories to exist.
- The unknown-path case in the later preview check will need work. `http.FileServer` returns its own plain 404, not the `404.html` page. That belongs to the preview verification task, so I left it alone.