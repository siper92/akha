package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/siper92/akha/projects/flow_gen/internal/utils"
	"github.com/spf13/cobra"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	utils.StopOnError(newRootCmd().ExecuteContext(ctx))
}

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "akha_utils",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(newSourceMapCmd(), newSeedCmd())

	return root
}
