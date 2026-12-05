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

	if err := newRootCmd().ExecuteContext(ctx); err != nil {
		utils.Error("%v", err)
		stop()
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "flow_gen",
		Short:         "Generate content with AI flows",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(newSiteCmd())

	return root
}
