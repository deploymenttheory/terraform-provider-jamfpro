package app_installer_global_settings

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/app_installers"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// constructAppInstallerGlobalSettings constructs a ResponseJamfAppCatalogGlobalSettings object from the provided schema data.
// TODO(sdk-v2): ResponseJamfAppCatalogGlobalSettings (wrapper with EndUserExperienceSettings) is missing in go-sdk-jamfpro-v2 v0.18.0
func constructAppInstallerGlobalSettings(d *schema.ResourceData) (*jamfpro.ResponseJamfAppCatalogGlobalSettings, error) {
	settings := &app_installers.DeploymentSubsetNotificationSettings{}

	if v, ok := d.GetOk("notification_message"); ok {
		settings.NotificationMessage = v.(string)
	}
	if v, ok := d.GetOk("notification_interval"); ok {
		settings.NotificationInterval = v.(int)
	}
	if v, ok := d.GetOk("deadline_message"); ok {
		settings.DeadlineMessage = v.(string)
	}
	if v, ok := d.GetOk("deadline"); ok {
		settings.Deadline = v.(int)
	}
	if v, ok := d.GetOk("quit_delay"); ok {
		settings.QuitDelay = v.(int)
	}
	if v, ok := d.GetOk("complete_message"); ok {
		settings.CompleteMessage = v.(string)
	}
	if v, ok := d.GetOk("relaunch"); ok {
		val := v.(bool)
		settings.Relaunch = &val
	}
	if v, ok := d.GetOk("suppress"); ok {
		val := v.(bool)
		settings.Suppress = &val
	}

	// TODO(sdk-v2): ResponseJamfAppCatalogGlobalSettings (wrapper with EndUserExperienceSettings) is missing in go-sdk-jamfpro-v2 v0.18.0
	resource := &jamfpro.ResponseJamfAppCatalogGlobalSettings{
		EndUserExperienceSettings: *settings,
	}

	resourceJSON, err := json.MarshalIndent(resource, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Jamf App Catalog Global Settings to JSON: %w", err)
	}

	log.Printf("[DEBUG] Constructed Jamf App Catalog Global Settings JSON:\n%s\n", string(resourceJSON))

	return resource, nil
}
