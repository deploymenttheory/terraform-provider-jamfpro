package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro"
)

func main() {
	client, err := jamfpro.NewClientFromEnv()
	if err != nil {
		log.Fatalf("Failed to initialize Jamf Pro client: %v", err)
	}

	appInstallers, _, err := client.JamfProAPI.AppInstallers.ListTitlesV1(context.Background(), nil)
	if err != nil {
		log.Fatalf("Error fetching Jamf App Catalog App Installer list: %v", err)
	}

	appInstallerJSON, err := json.MarshalIndent(appInstallers, "", "    ")
	if err != nil {
		log.Fatalf("Error marshaling Jamf App Catalog App Installer list data: %v", err)
	}

	err = os.WriteFile("app_catalog_app_installer_titles.json", appInstallerJSON, 0644)
	if err != nil {
		log.Fatalf("Error writing to file: %v", err)
	}

	fmt.Println("App Catalog data written to app_catalog_app_installer_titles.json")
}
