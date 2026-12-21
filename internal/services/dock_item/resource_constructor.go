package dock_item

import (
	"encoding/xml"
	"fmt"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/dock_items"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// constructResource constructs a dock_items.Request object from the provided framework resource model.
func constructResource(data *dockItemResourceModel) (*dock_items.Request, diag.Diagnostics) {
	var diags diag.Diagnostics

	resource := &dock_items.Request{
		Name:     data.Name.ValueString(),
		Type:     data.Type.ValueString(),
		Path:     data.Path.ValueString(),
		Contents: data.Contents.ValueString(),
	}

	resourceXML, err := xml.MarshalIndent(resource, "", "  ")
	if err != nil {
		diags.AddError(
			"Failed to marshal Jamf Pro Dock Item",
			fmt.Sprintf("Failed to marshal Jamf Pro Dock Item '%s' to XML: %v", resource.Name, err),
		)
		return nil, diags
	}

	log.Printf("[DEBUG] Constructed Jamf Pro Dock Item XML:\n%s\n", string(resourceXML))

	return resource, diags
}
