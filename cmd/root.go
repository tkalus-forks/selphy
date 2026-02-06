package cmd

import (
	"log/slog"
	"os"

	"github.com/spf13/cobra"
)

var debug bool

func RootCmd() *cobra.Command {
	var cmd = &cobra.Command{
		Use:   "selphy",
		Short: "Command-line support for Canon Sephy printers",
		Long: `Command line support for printing photos on the Canon Selphy printer series.
    Derived from software originally published by Wilmer van der Gaast at http://wilmer.gaa.st/selphy/.`,
	}

	cmd.AddCommand(printCmd())
	cmd.PersistentFlags().BoolVar(&debug, "debug", false, "Enable debug logging")

	return cmd
}

func logger() *slog.Logger {
	level := slog.LevelInfo
	if debug {
		level = slog.LevelDebug
	}
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
}
