package main

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/theabtest/ab/internal/commands/scaffold"
	"github.com/theabtest/ab/internal/commands/version"
	"github.com/theabtest/ab/internal/logger"
)

var log = logger.Create("AB")

func main() {
	rootCmd := &cobra.Command{
		Use:   "ab",
		Short: "AB CLI",
	}

	rootCmd.AddCommand(
		scaffold.NewCommand(),
		version.NewCommand(),
	)

	if err := rootCmd.Execute(); err != nil {
		log.Error("command failed", "error", err)
		os.Exit(1)
	}
}
