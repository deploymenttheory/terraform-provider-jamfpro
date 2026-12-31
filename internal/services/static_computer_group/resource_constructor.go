// staticcomputergroup_object.go
package static_computer_group

import (
	"encoding/xml"
	"fmt"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/computer_groups"
	sharedschemas "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/shared_schemas"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// constructJamfProStaticComputerGroup constructs a ResourceComputerGroup object from the provided schema data.
func construct(d *schema.ResourceData) (*computer_groups.RequestComputerGroup, error) {
	resource := &computer_groups.RequestComputerGroup{
		Name:    d.Get("name").(string),
		IsSmart: false,
	}

	resource.Site = sharedschemas.ConstructSharedResourceSiteV2(d.Get("site_id").(int))

	if rawConfig := d.GetRawConfig(); !rawConfig.IsNull() {
		if raw := rawConfig.GetAttr("assigned_computer_ids"); !raw.IsNull() {
			assignedComputers := d.Get("assigned_computer_ids").(*schema.Set).List()
			computers := make([]computer_groups.Computer, 0, len(assignedComputers))
			for _, id := range assignedComputers {
				computers = append(computers, computer_groups.Computer{
					ID: id.(int),
				})
			}
			resource.Computers = &computers
		}
	}

	resourceXML, err := xml.MarshalIndent(resource, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Jamf Pro Computer Group '%s' to XML: %w", resource.Name, err)
	}

	log.Printf("[DEBUG] Constructed Jamf Pro Computer Group XML:\n%s\n", string(resourceXML))

	return resource, nil
}

// Helper functions for nested structures
