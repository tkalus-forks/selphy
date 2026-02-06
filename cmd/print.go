package cmd

import (
	"github.com/spf13/cobra"
	"github.com/tkalus-forks/selphy/internal/selphy"
)

func printCmd() *cobra.Command {
	var printerIP string
	var printerMAC string
	var border bool

	var printCmd = &cobra.Command{
		Use:   "print",
		Short: "Print photo",
		Long:  "Print photo",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			p := selphy.NewPrinter(printerMAC, printerIP)
			p.SetLogger(logger())
			for _, path := range args {
				if err := p.AddJobPath(path, border); err != nil {
					return err
				}
			}
			return p.Start(cmd.Context())
		},
	}

	printCmd.Flags().StringVarP(&printerIP, "printer", "p", selphy.DefaultDiscoverAddr, "IP address of the printer")
	printCmd.Flags().StringVar(&printerMAC, "printer-mac", "", "MAC address of the printer")
	printCmd.Flags().BoolVar(&border, "border", false, "Allow white borders, don't crop")

	return printCmd
}
