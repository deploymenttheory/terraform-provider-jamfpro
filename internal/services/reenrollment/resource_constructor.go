package reenrollment

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/reenrollment"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// constructReenrollmentSettings constructs a ResourceReenrollment object from the provided schema data and logs its XML representation.
func construct(d *schema.ResourceData) (*reenrollment.ResourceReenrollmentSettings, error) {
	resource := &reenrollment.ResourceReenrollmentSettings{
		FlushLocationInformation:        d.Get("flush_location_information").(bool),
		FlushLocationInformationHistory: d.Get("flush_location_information_history").(bool),
		FlushPolicyHistory:              d.Get("flush_policy_history").(bool),
		FlushExtensionAttributes:        d.Get("flush_extension_attributes").(bool),
		FlushSoftwareUpdatePlans:        d.Get("flush_software_update_plans").(bool),
		FlushMdmQueue:                   d.Get("flush_mdm_queue").(string),
	}

	resourceJSON, err := json.MarshalIndent(resource, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Jamf Pro Reenrollment to JSON: %w", err)
	}

	log.Printf("[DEBUG] Constructed Jamf Pro Reenrollment JSON:\n%s\n", string(resourceJSON))

	return resource, nil
}
