package jamf_protect

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/jamf_protect"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type ProtectResources struct {
	Registration *jamf_protect.RequestJamfProtectRegistration
	Settings     *jamf_protect.RequestJamfProtectSettings
}

// construct creates a new instance of Jamf Protect registration and settings based on the provided schema.
func construct(d *schema.ResourceData) (*ProtectResources, error) {
	registration := &jamf_protect.RequestJamfProtectRegistration{
		ProtectURL: d.Get("protect_url").(string),
		ClientID:   d.Get("client_id").(string),
		Password:   d.Get("password").(string),
	}

	registrationJSON, err := json.MarshalIndent(registration, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Jamf Protect Registration to JSON: %w", err)
	}

	log.Printf("[DEBUG] Constructed Jamf Protect Registration JSON:\n%s\n", string(registrationJSON))

	settings := &jamf_protect.RequestJamfProtectSettings{
		AutoInstall: d.Get("auto_install").(bool),
	}

	settingsJSON, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Jamf Protect Settings to JSON: %w", err)
	}

	log.Printf("[DEBUG] Constructed Jamf Protect Settings JSON:\n%s\n", string(settingsJSON))

	return &ProtectResources{
		Registration: registration,
		Settings:     settings,
	}, nil
}
