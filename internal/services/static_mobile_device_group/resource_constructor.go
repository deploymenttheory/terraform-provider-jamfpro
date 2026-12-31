// staticmobiledevicegroup_object.go
package static_mobile_device_group

import (
	"encoding/xml"
	"fmt"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/mobile_device_groups"
	sharedschemas "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/shared_schemas"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// constructJamfProStaticMobileDeviceGroup constructs a ResourceMobileDeviceGroup object from the provided schema data.
func construct(d *schema.ResourceData) (*mobile_device_groups.RequestMobileDeviceGroup, error) {
	resource := &mobile_device_groups.RequestMobileDeviceGroup{
		Name:    d.Get("name").(string),
		IsSmart: false,
	}

	resource.Site = sharedschemas.ConstructSharedResourceSiteV2(d.Get("site_id").(int))

	if resourceConfig := d.GetRawConfig(); !resourceConfig.IsNull() {
		if raw := resourceConfig.GetAttr("assigned_mobile_device_ids"); !raw.IsNull() {
			assignedMobileDevices := d.Get("assigned_mobile_device_ids").(*schema.Set).List()
			mobile_devices := make([]mobile_device_groups.MobileDeviceSubsetItem, 0, len(assignedMobileDevices))
			for _, id := range assignedMobileDevices {
				mobile_devices = append(mobile_devices, mobile_device_groups.MobileDeviceSubsetItem{
					ID: id.(int),
				})
			}
			resource.MobileDevices = &mobile_devices
		}
	}

	resourceXML, err := xml.MarshalIndent(resource, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Jamf Pro Mobile Device Group '%s' to XML: %w", resource.Name, err)
	}

	log.Printf("[DEBUG] Constructed Jamf Pro Mobile Device Group XML:\n%s\n", string(resourceXML))

	return resource, nil
}

// Helper functions for nested structures
