package cli

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/joeblew999/infra/core/tooling/pkg/ui"
)

func NewServerCmd() *cobra.Command {
	var (
		port int
		host string
	)

	cmd := &cobra.Command{
		Use:   "server",
		Short: "Run tooling web GUI server",
		Long: `Start the tooling web GUI server for visual deployment management.

The GUI provides:
  • Real-time deployment progress (via SSE)
  • Authentication status
  • Deployment history
  • Interactive deployment controls (coming soon)

The GUI reuses core's template system and Datastar integration,
ensuring a consistent look and feel across the platform.`,
		Example: `  # Start server on default port 3000
  core-tool server

  # Start on custom port
  core-tool server --port 8080

  # Start on all interfaces
  core-tool server --host 0.0.0.0`,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Create UI store
			store := ui.NewStore(ui.InitialSnapshot())

			// Create listener
			addr := fmt.Sprintf("%s:%d", host, port)
			listener, err := net.Listen("tcp", addr)
			if err != nil {
				return fmt.Errorf("listen on %s: %w", addr, err)
			}

			// Setup context with signal handling
			ctx, cancel := context.WithCancel(cmd.Context())
			defer cancel()

			sigCh := make(chan os.Signal, 1)
			signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
			go func() {
				<-sigCh
				fmt.Fprintf(cmd.OutOrStdout(), "\n🛑 Shutting down server...\n")
				cancel()
			}()

			fmt.Fprintf(cmd.OutOrStdout(), "🚀 Tooling GUI server starting on http://%s\n", listener.Addr().String())
			fmt.Fprintf(cmd.OutOrStdout(), "📊 Open in your browser to view deployment status\n")
			fmt.Fprintf(cmd.OutOrStdout(), "🔄 Real-time updates enabled via Server-Sent Events\n")
			fmt.Fprintf(cmd.OutOrStdout(), "\n")

			// Run server (blocks until context cancelled)
			if err := ui.RunServer(ctx, listener, store); err != nil {
				if err == http.ErrServerClosed {
					return nil
				}
				return fmt.Errorf("server error: %w", err)
			}

			return nil
		},
	}

	cmd.Flags().IntVar(&port, "port", 3000, "Port to listen on")
	cmd.Flags().StringVar(&host, "host", "127.0.0.1", "Host to bind to (use 0.0.0.0 for all interfaces)")

	return cmd
}
