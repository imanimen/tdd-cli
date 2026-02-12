package cmd

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
)

func TestHelloCommand(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		verbose bool
		want    string
	}{
		{
			name:    "default name, no verbose",
			args:    []string{},
			verbose: false,
			want:    "Hello, world!\n",
		},
		{
			name:    "custom name, no verbose",
			args:    []string{"Alice"},
			verbose: false,
			want:    "Hello, Alice!\n",
		},
		{
			name:    "default name + verbose",
			args:    []string{},
			verbose: true,
			want:    "[VERBOSE] Greeting user: world\nHello, world!\n",
		},
		{
			name:    "custom name + verbose",
			args:    []string{"Bob"},
			verbose: true,
			want:    "[VERBOSE] Greeting user: Bob\nHello, Bob!\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// fresh root command for each test case
			root := &cobra.Command{
				Use: "devtool",
			}

			// copy the persistent flag definition
			root.PersistentFlags().BoolP("verbose", "v", false, "verbose output")

			// create a fresh hello command for each test
			hello := &cobra.Command{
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

					out := cmd.OutOrStdout()

					if verbose {
						fmt.Fprintf(out, "[VERBOSE] Greeting user: %s\n", name)
					}

					fmt.Fprintf(out, "Hello, %s!\n", name)
				},
			}

			root.AddCommand(hello)

			// capture output
			var stdout bytes.Buffer
			root.SetOut(&stdout)
			root.SetErr(&stdout) // also capture potential errors

			// set the verbose flag if requested
			if tt.verbose {
				_ = root.PersistentFlags().Set("verbose", "true")
			}

			// prepare command line
			cmdLine := append([]string{"hello"}, tt.args...)
			root.SetArgs(cmdLine)

			// run
			err := root.Execute()
			if err != nil {
				t.Fatalf("Execute() failed: %v", err)
			}

			// compare
			assert.Equal(t, tt.want, stdout.String())
		})
	}
}
