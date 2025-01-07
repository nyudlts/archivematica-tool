package cmd

import (
	"fmt"
	"runtime/debug"

	"github.com/spf13/cobra"
)

func init() {
	infoCmd.Flags().StringVar(&config, "config", "", "")
	rootCmd.AddCommand(infoCmd)
}

var infoCmd = &cobra.Command{
	Use: "info",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("am-tool v%s\n", version)
		var err error
		amClient, err = getClient()
		if err != nil {
			panic(err)
		}

		fmt.Printf("go-archivematica: %s\n", amClient.GetVersion())

		buildInfo, ok := debug.ReadBuildInfo()
		if !ok {
			panic(fmt.Errorf("unable to read build info"))
		}
		fmt.Println("\nBuild Info\n==========")
		fmt.Println(buildInfo)
	},
}
