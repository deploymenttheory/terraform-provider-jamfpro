package managed_software_update_feature_toggle

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/managed_software_updates"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// constructManagedSoftwareUpdateFeatureToggle constructs a Managed Software Update Feature Toggle object from the provided schema data
func constructManagedSoftwareUpdateFeatureToggle(d *schema.ResourceData) (*managed_software_updates.RequestFeatureToggle, error) {
	resource := &managed_software_updates.RequestFeatureToggle{
		Toggle: d.Get("toggle").(bool),
	}

	resourceJSON, err := json.MarshalIndent(resource, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Managed Software Update Feature Toggle to JSON: %w", err)
	}

	log.Printf("[DEBUG] Constructed Managed Software Update Feature Toggle JSON:\n%s\n", string(resourceJSON))

	return resource, nil
}
