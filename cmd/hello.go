package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var helloCmd = &cobra.Command{
	Use:   "hello [name]",
	Short: "Prints a greeting",
	Long:  `Greets the user or the world if no name is provided.`,
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := "world"
		if len(args) == 1 {
			name = args[0]
		}

		verbose, _ := cmd.Root().PersistentFlags().GetBool("verbose")

		out := cmd.OutOrStdout() // ← this is the key

		if verbose {
			fmt.Fprintf(out, "[VERBOSE] Greeting user: %s\n", name)
		}

		fmt.Fprintf(out, "Hello, %s!\n", name)
	},
}
