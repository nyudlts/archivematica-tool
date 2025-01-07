package cmd

import (
	"fmt"

	amatica "github.com/nyudlts/go-archivematica"

	"github.com/spf13/cobra"
)

var (
	ingests   bool
	transfers bool
	all       bool
)

func init() {
	clrCommand.Flags().StringVar(&config, "config", "", "")
	clrCommand.Flags().BoolVar(&ingests, "ingests", false, "")
	clrCommand.Flags().BoolVar(&transfers, "transfers", false, "")
	rootCmd.AddCommand(clrCommand)
}

var clrCommand = &cobra.Command{
	Use: "clear",
	Run: func(cmd *cobra.Command, args []string) {

		if ingests || transfers || all {
			var err error
			amClient, err = amatica.NewAMClient(config, 20)
			if err != nil {
				panic(err)
			}
		}

		if transfers {
			fmt.Println("Clearing completed transfers")
			completedTransfers, err := amClient.GetCompletedTransfers()
			if err != nil {
				panic(err)
			}

			completedTransfersMap, err := amClient.GetCompletedTransfersMap(completedTransfers)
			if err != nil {
				panic(err)
			}

			for k, v := range completedTransfersMap {
				fmt.Printf("clearing %s: %s\n", k, v.Name)
				_, err := amClient.DeleteTransfer(v.UUID)
				if err != nil {
					panic(err)
				}
				fmt.Printf("%s: %s cleared\n", k, v.Name)
			}
		}

		if ingests {
			completedIngests, err := amClient.GetCompletedIngests()
			if err != nil {
				panic(err)
			}

			completedIngestsMap, err := amClient.GetCompletedIngestsMap(completedIngests)
			if err != nil {
				panic(err)
			}

			for k, v := range completedIngestsMap {
				fmt.Printf("clearing %s: %s\n", k, v.Name)
				_, err := amClient.DeleteIngest(v.UUID)
				if err != nil {
					panic(err)
				}
				fmt.Printf("%s: %s cleared\n", k, v.Name)
			}
		}
	},
}
