package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/spf13/cobra"

	"github.com/siper92/akha/projects/flow_gen/internal/utils"
	"github.com/siper92/akha/projects/flow_gen/internal/view"
)

type viewFlags struct {
	addr string
}

func (f *viewFlags) bind(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.addr, "addr", "127.0.0.1:8088", "listen address")
}

func main() {
	utils.StopOnError(newRootCmd().Execute())
}

func newRootCmd() *cobra.Command {
	var flags viewFlags
	cmd := &cobra.Command{
		Use:           "view <run context dir>",
		Short:         "Preview a run context folder in the browser",
		Args:          cobra.ExactArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		Run: func(cmd *cobra.Command, args []string) {
			utils.StopOnError(runView(cmd.Context(), flags, args[0]))
		},
	}
	flags.bind(cmd)

	return cmd
}

func runView(_ context.Context, flags viewFlags, root string) error {
	srv := utils.StopRun(view.New(view.Params{Root: root, Addr: flags.addr}))
	fmt.Printf("viewing %s on http://%s\n", root, flags.addr)

	if err := http.ListenAndServe(flags.addr, srv.Handler()); err != nil {
		return fmt.Errorf("serve %s on %s: %w", root, flags.addr, err)
	}

	return nil
}
