package scaffold

import (
	"encoding/json"

	"github.com/spf13/cobra"
	"github.com/theabtest/ab/internal/logger"
)

var log = logger.Create("ScaffoldCommand")

func NewCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "scaffold",
		Short: "Create a new AB workspace",
		RunE: func(cmd *cobra.Command, args []string) error {
			input, err := RunForm()
			if err != nil {
				return err
			}

			if input == nil {
				log.Info("scaffold cancelled")
				return nil
			}

			log.Info(
				"collected workspace configuration", "data", input,
			)

			data, err := json.MarshalIndent(input, "", "  ")
			if err != nil {
				return err
			}

			log.Info("summarized data")

			cmd.Println(string(data))

			return nil
		},
	}
}
