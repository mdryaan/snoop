package cmd

import (
	"fmt"

	"github.com/mdryaan/snoop/pkg/version"
	"github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version and build information",
	Run: func(cmd *cobra.Command, args []string) {
		v := version.Get()
		fmt.Printf("snoop %s\n", v.Version)
		fmt.Printf("  commit:    %s\n", v.Commit)
		fmt.Printf("  built:     %s\n", v.BuildDate)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
