// allowedfileextensions_object.go
package allowed_file_extension

import (
	"encoding/xml"
	"fmt"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/allowed_file_extensions"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// constructJamfProAllowedFileExtension creates a new ResourceAllowedFileExtension instance from Terraform data and serializes it to XML.
func construct(d *schema.ResourceData) (*allowed_file_extensions.RequestAllowedFileExtension, error) {
	resource := &allowed_file_extensions.RequestAllowedFileExtension{
		Extension: d.Get("extension").(string),
	}

	resourceXML, err := xml.MarshalIndent(resource, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Jamf Pro Allowed File Extension '%s' to XML: %w", resource.Extension, err)
	}

	log.Printf("[DEBUG] Constructed Jamf Pro Allowed File Extension XML:\n%s\n", string(resourceXML))

	return resource, nil
}
