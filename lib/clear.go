package lib

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	amatica "github.com/nyudlts/go-archivematica"
)

func ClearPackages(ingests, transfers, all bool, config string) error {

	logFile, err := os.OpenFile(filepath.Join(logLocation, "archivematica-clear.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0775)
	if err != nil {
		return fmt.Errorf("error opening log file: %v", err)
	}
	defer logFile.Close()
	log.SetOutput(logFile)

	//check for at least one flag
	if ingests || transfers || all {
		var err error
		client, err = amatica.NewAMClient(config, 20)
		if err != nil {
			log.Printf("[error] creating AM client: %v", err)
			return fmt.Errorf("error creating AM client: %v", err)

		}
	} else {
		log.Printf("[error] please specify at least one of --ingests, --transfers, or --all")
		return fmt.Errorf("please specify at least one of --ingests, --transfers, or --all")
	}

	//clear transfers
	if all || transfers {
		fmt.Println("Clearing completed transfers")
		completedTransfers, err := client.GetCompletedTransfers()
		if err != nil {
			log.Printf("[error] getting completed transfers: %v", err)
			return fmt.Errorf("error getting completed transfers: %v", err)
		}

		completedTransfersMap, err := client.GetCompletedTransfersMap(completedTransfers)
		if err != nil {
			log.Printf("[error] error getting completed transfers map: %v", err)
			return fmt.Errorf("error getting completed transfers map: %v", err)
		}

		for k, v := range completedTransfersMap {
			fmt.Printf("  clearing %s: %s\n", k, v.Name)
			if err := client.DeleteTransfer(v.UUID); err != nil {
				log.Printf("[error] deleting transfer %s: %v", k, err)
				continue
			}
			log.Printf("[info] transfer %s: %s cleared\n", k, v.Name)
			fmt.Printf("  transfer %s: %s cleared\n", k, v.Name)
		}
	}

	//clear ingests
	if ingests || all {
		completedIngests, err := client.GetCompletedIngests()
		if err != nil {
			log.Printf("[error] getting completed ingests: %v", err)
			return fmt.Errorf("error getting completed ingests: %v", err)
		}

		completedIngestsMap, err := client.GetCompletedIngestsMap(completedIngests)
		if err != nil {
			log.Printf("[error] error getting completed ingests map: %v", err)
			return fmt.Errorf("error getting completed ingests map: %v", err)
		}

		for k, v := range completedIngestsMap {
			fmt.Printf("  clearing %s: %s\n", k, v.Name)
			if err := client.DeleteIngest(v.UUID); err != nil {
				fmt.Printf("  error deleting ingest %s: %v\n", k, err)
				log.Printf("[error] deleting ingest %s: %v", k, err)
				continue
			}
			fmt.Printf("  ingest %s: %s cleared\n", k, v.Name)
			log.Printf("[info] ingest %s: %s cleared\n", k, v.Name)
		}
	}

	return nil
}
