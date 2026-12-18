package main

import (
	"fmt"
	"net/http"

	"github.com/spf13/cobra"

	"github.com/siper92/akha/projects/flow_gen/internal/utils"
	"github.com/siper92/akha/projects/flow_gen/internal/view"
)

func main() {
	utils.StopOnError(newRootCmd().Execute())
}

func newRootCmd() *cobra.Command {
	var addr string

	cmd := &cobra.Command{
		Use:   "view <run context dir>",
		Short: "Preview a run context folder in the browser",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			srv := utils.StopRun(view.New(view.Params{Root: args[0], Addr: addr}))
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "viewing %s on http://%s\n", args[0], addr)

			return http.ListenAndServe(addr, srv.Handler())
		},
	}

	cmd.Flags().StringVar(&addr, "addr", "127.0.0.1:8088", "listen address")

	return cmd
}
