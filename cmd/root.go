package cmd

import (
  "github.com/spf13/cobra"
)

func RootCmd() *cobra.Command {
  var cmd = &cobra.Command{
    Use:   "selphy",
    Short: "Command-line support for Canon Sephy printers",
    Long: `Command line support for printing photos on the Canon Selphy printer series.
    Derived from software originally published by Wilmer van der Gaast at http://wilmer.gaa.st/selphy/.`,
  }

  cmd.AddCommand(printCmd())

  return cmd
}
