package version

import (
	"fmt"

	"github.com/spf13/cobra"
)

func NewCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print AB version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf(
				"AB %s\nCommit: %s\nBuilt: %s\n",
				Version,
				Commit,
				Date,
			)
		},
	}
}
