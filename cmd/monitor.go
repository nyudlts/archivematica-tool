package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	monitorCommand.Flags().StringVar(&config, "config", "", "the location of a go-archivematica.yml config")
	rootCmd.AddCommand(monitorCommand)
}

var monitorCommand = &cobra.Command{
	Use: "monitor",
	Run: func(cmd *cobra.Command, args []string) {
		var err error
		amClient, err = getClient()
		if err != nil {
			panic(err)
		}

		if err := monitor(); err != nil {
			panic(err)
		}
	},
}

func monitor() error {
	fmt.Println("++ Archivematica Monitor ++")
	unapprovedTransfers, err := amClient.GetUnapprovedTransfers()
	if err != nil {
		return err
	}

	fmt.Println("\n== Unapproved Transfers ==")
	for _, unapprovedTransfer := range unapprovedTransfers.Results {
		xfrmd, err := amClient.GetTransferStatus(unapprovedTransfer.UUID.String())
		if err != nil {
			return (err)
		}
		fmt.Println(xfrmd)
	}

	completedTransfers, err := amClient.GetCompletedTransfers()
	if err != nil {
		return (err)
	}

	fmt.Println("\n== Completed Transfers ==")
	for _, completedTransfer := range completedTransfers.Results {
		xfrmd, err := amClient.GetTransferStatus(completedTransfer)
		if err != nil {
			return (err)
		}
		fmt.Println(xfrmd)
	}

	completedIngests, err := amClient.GetCompletedIngests()
	if err != nil {
		return err
	}
	fmt.Println("\n== Completed Ingests ==")
	for _, completedIngest := range completedIngests.Results {
		igmd, err := amClient.GetIngestStatus(completedIngest)
		if err != nil {
			return err
		}
		fmt.Println(igmd)
	}
	fmt.Println()
	return nil
}
