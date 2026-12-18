I wrote `internal/config/config.go`, the config model for this task. Nothing was compiled or run, because commands can't be run in this environment.

**Created**
- `internal/config/config.go`: package `config`.
  - `Config` struct with the nine fields and their mapstructure tags: `site-name`, `lang`, `base-path`, `credit-line`, `content`, `templates`, `static`, `out`, `port`.
  - `SetDefaults(v)` sets the defaults from the spec: "Travel Guides", "en", "/", the credit line, "content", "templates", "static", "dist", and 8080.
  - `Load(v)` unmarshals the viper values into a `Config` and does not validate them.
  - `(c Config) Validate()` checks that the content, templates, and static paths exist and are directories, that `BasePath` starts and ends with `/`, that `Lang` is not blank, and that `Port` is 1 to 65535. It returns every failure together through `errors.Join`.

**Decision for you:** the spec says the directories must "exist". I also reject a path that exists but is a file, since the build would fail on it later. Say if you want only the existence check.

The next task is the root command in `cmd/root.go`.