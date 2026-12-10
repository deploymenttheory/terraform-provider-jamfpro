// sites_data_object.go
package site

import (
	"encoding/xml"
	"fmt"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/sites"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// constructJamfProSite constructs a SharedResourceSite object from the provided schema data.
func construct(d *schema.ResourceData) (*sites.RequestSite, error) {
	resource := &sites.RequestSite{
		Name: d.Get("name").(string),
	}

	// Serialize and pretty-print the Site object as XML for logging
	resourceXML, err := xml.MarshalIndent(resource, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Jamf Pro Site '%s' to XML: %w", resource.Name, err)
	}

	log.Printf("[DEBUG] Constructed Jamf Pro Site XML:\n%s\n", string(resourceXML))

	return resource, nil
}
