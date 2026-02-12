package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

var rootCmd = &cobra.Command{
	Use:     "devtool",
	Short:   "Development tool",
	Long:    `Development tool`,
	Version: fmt.Sprintf("%s (commit %s, built %s)", version, commit, date),
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
func init() {
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "verbose output")

	// add sub commands
	rootCmd.AddCommand(helloCmd)
}
