package cmd

import (
	"fmt"

	amatica "github.com/nyudlts/go-archivematica"
	"github.com/spf13/cobra"
)

func init() {
	searchCmd.Flags().StringVar(&config, "config", "", "")
	searchCmd.Flags().StringVar(&packageType, "type", "", "")
	searchCmd.Flags().StringVar(&packageStatus, "status", "", "")
	searchCmd.Flags().StringVar(&packagePath, "path", "", "")
	rootCmd.AddCommand(searchCmd)
}

var searchCmd = &cobra.Command{
	Use: "search",
	Run: func(cmd *cobra.Command, args []string) {
		var err error
		client, err = amatica.NewAMClient(config, 20)
		if err != nil {
			panic(err)
		}

		setPointers()
		printPointers()

		packs, _ := client.FilterPackages(typePtr, statusPtr, pathPtr)

		fmt.Println(len(packs))

		/*

			if len(packs) > 0 {

				for i, pack := range packs {
					b, err := json.Marshal(pack)
					if err != nil {
						panic(err)
					}

					fmt.Printf("%d.  %s\n\n", i+1, string(b))
				}
			} else {
				fmt.Println("No matching packages found")
			}
		*/
	},
}
