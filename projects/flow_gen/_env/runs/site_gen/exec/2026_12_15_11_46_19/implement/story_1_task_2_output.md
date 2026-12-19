I created `main.go` for the "define entry point" task.

**Created**
- `main.go`: package `main` with a `main()` function. It calls `cmd.Execute()` and, if that returns an error, prints the error to stderr and exits with status 1. It imports `travelguides/cmd`, so it will only compile once the root command task defines `cmd.Execute()`.

I did not change `go.mod`, which already exists with module `travelguides` and the cobra and viper requirements.