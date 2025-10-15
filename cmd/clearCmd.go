package cmd

import (
	"fmt"

	"github.com/nyudlts/am-tool/lib"
	"github.com/spf13/cobra"
)

var (
	ingests   bool
	transfers bool
	all       bool
)

func init() {
	clrCommand.Flags().StringVarP(&config, "config", "c", "", "")
	clrCommand.Flags().BoolVarP(&ingests, "ingests", "i", false, "")
	clrCommand.Flags().BoolVarP(&transfers, "transfers", "t", false, "")
	clrCommand.Flags().BoolVarP(&all, "all", "a", false, "")
	clrCommand.MarkFlagRequired("config")
	rootCmd.AddCommand(clrCommand)
}

var clrCommand = &cobra.Command{
	Use: "clear",
	Run: func(cmd *cobra.Command, args []string) {
		if err := lib.ClearPackages(ingests, transfers, all, config); err != nil {
			fmt.Printf("error clearing packages: %v\n", err)
		}
	},
}
