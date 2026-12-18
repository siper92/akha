Created `cmd/root.go`. It defines the root command `travelguides`, `Execute()`, and the `init()` and `initConfig()` functions as specified.

## Files

**Created**
- `cmd/root.go`: the cobra root command and its configuration setup.
  - `rootCmd` is the root command named `travelguides`. It silences cobra's own error and usage output, because `main` prints errors.
  - `Execute() error` runs the root command.
  - `init()` registers the persistent flags `--content`, `--templates`, `--static`, `--out`, `--site-name`, `--lang`, and `--base-path`. It binds each to the viper key of the same name and attaches `initConfig` as the cobra initializer.
  - `initConfig()` calls `config.SetDefaults` on the global viper instance, sets the environment prefix to `TG`, enables `AutomaticEnv`, and replaces `-` with `_` in key names. For example, `site-name` maps to `TG_SITE_NAME`.

**Not changed**
- `internal/config/config.go` already matched the spec, so I left it alone.
- `main.go`, `go.mod`, and `go.sum` were already present and I did not touch them.

## Decisions

- The flags have empty default values, and their help text states the real default (for example `default "content"`). The defaults live only in `config.SetDefaults`, so they are not duplicated. Viper uses the defaults from `SetDefaults` when a flag is not given.
- I could not compile or run the program, since commands cannot be run in this environment. The file only depends on `config.SetDefaults` and the cobra and viper packages already in `go.mod`.