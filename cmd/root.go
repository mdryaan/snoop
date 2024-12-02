// Package cmd contains all snoop CLI commands.
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "snoop",
	Short: "A local HTTP traffic inspector",
	Long: `snoop starts a local HTTP server and logs every incoming request
in detail — method, path, headers, body, query params, timestamp, and
response time. Useful for debugging webhooks, testing API clients, and
inspecting HTTP traffic locally.`,
}

// Execute is the entry point called by main.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().Bool("no-color", false, "Disable colored output")
}
