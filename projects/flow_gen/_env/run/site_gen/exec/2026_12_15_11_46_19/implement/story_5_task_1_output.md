I created `internal/site/routes.go`. It is the only file changed for this task.

- **`Routes`** struct with a `BasePath` field, and `NewRoutes(basePath)` to build it.
- **Methods:** `Home()` returns `/`, `Cities()` returns `/cities/`, `City(slug)` returns `/cities/<slug>/`, `About()` returns `/about/`, and `NotFound()` returns `/404.html`. All of them apply the base path.
- **`Asset(path)`** prefixes `static/` to the path, so `css/main.css` becomes `<base>static/css/main.css`. This matches the `dist/static/` layout from the file structure.
- **`Image(path)`** applies only the base path. The path is expected in the form `images/<slug>/<file>`, which is the form `content.Image.Src` already uses, so no extra prefix is added.
- **`join`** is a private helper. It trims the trailing slash of the base path and the leading slash of the input, so a base path of `/` and one of `/sub/` both produce paths without doubled slashes.

I did not write `routes_test.go`. The task covers only the routes file, and the test file belongs to a later step.