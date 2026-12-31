package access_management_settings

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/access_management_settings"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var (
	ErrMarshalAccessManagement = fmt.Errorf("failed to marshal Jamf Pro Access Management Settings to JSON")
)

// constructAccessManagementSettings constructs a ResourceAccessManagementSettings object from the provided schema data
func constructAccessManagementSettings(d *schema.ResourceData) (*access_management_settings.ResourceAccessManagementSettings, error) {
	resource := &access_management_settings.ResourceAccessManagementSettings{
		AutomatedDeviceEnrollmentServerUuid: d.Get("automated_device_enrollment_server_uuid").(string),
	}

	resourceJSON, err := json.MarshalIndent(resource, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrMarshalAccessManagement, err.Error())
	}

	log.Printf("[DEBUG] Constructed Jamf Pro Access Management Settings JSON:\n%s\n", string(resourceJSON))

	return resource, nil
}
