package cmd

import (
	amatica "github.com/nyudlts/go-archivematica"
	"github.com/spf13/cobra"
)

const version = "0.2.0"

var (
	config   string
	amClient *amatica.AMClient
)

var rootCmd = &cobra.Command{
	Use: "",
	Run: func(cmd *cobra.Command, args []string) {},
}

func Execute() {
	rootCmd.Execute()
}

func getClient() (*amatica.AMClient, error) {
	client, err := amatica.NewAMClient(config, 20)
	if err != nil {
		return nil, err
	}
	return client, nil
}
