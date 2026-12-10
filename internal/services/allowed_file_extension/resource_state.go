// allowedfileextensions_state.go
package allowed_file_extension

import (
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/allowed_file_extensions"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// updateState updates the Terraform state with the latest Allowed File Extension information from the Jamf Pro API.
func updateState(d *schema.ResourceData, resp *allowed_file_extensions.ResourceAllowedFileExtension) diag.Diagnostics {
	var diags diag.Diagnostics

	if err := d.Set("extension", resp.Extension); err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}

	return diags
}
