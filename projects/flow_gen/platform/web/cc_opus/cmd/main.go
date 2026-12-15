// Flow UI — a demo web UI for inspecting flow runs.
//
//	go run ./cmd --config flow_ui.yaml --env ./_env --port 8080
//
// --env points at a folder holding many run_id_<N> folders. For this demo the
// data is served from hardcoded Go values (DemoSource); a real reader only needs
// to implement the Source interface.
//
// Files:
//
//	cmd/main.go         CLI (cobra + viper)
//	internal/server.go  gin server, routes, handlers, template rendering
//	internal/pages.go   page data types (one per template)
//	internal/model.go   domain types of a flow run
//	internal/format.go  display formatting helpers
//	internal/demo.go    hardcoded demo Source
//
// Styling: templates use tailwind classes; the compiled css is expected at
// asset/main.css (input: asset/input.css, tokens: tailwind.config.js).
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"cc_opus/internal"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := newRootCmd().ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	v := viper.New()

	cmd := &cobra.Command{
		Use:          "flowui",
		Short:        "Serve a web UI showing the progress of executed flow runs",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if cfg, _ := cmd.Flags().GetString("config"); cfg != "" {
				v.SetConfigFile(cfg)
				if err := v.ReadInConfig(); err != nil {
					return fmt.Errorf("read config %s: %w", cfg, err)
				}
			}

			return internal.Serve(cmd.Context(), internal.Options{
				Port:     v.GetInt("port"),
				EnvDir:   v.GetString("env"),
				AssetDir: v.GetString("assets"),
				Title:    v.GetString("title"),
				Debug:    v.GetBool("debug"),
			})
		},
	}

	f := cmd.Flags()
	f.String("config", "", "config file (yaml/json/toml)")
	f.String("env", "_env", "folder containing run_id_<N> flow run folders")
	f.Int("port", 8080, "http port")
	f.String("assets", "asset", "folder with static assets (main.css)")
	f.String("title", "Flow Gen", "application title shown in the UI")
	f.Bool("debug", false, "run gin in debug mode")

	for _, name := range []string{"env", "port", "assets", "title", "debug"} {
		_ = v.BindPFlag(name, f.Lookup(name))
	}
	v.SetEnvPrefix("FLOWUI")
	v.AutomaticEnv()

	return cmd
}
