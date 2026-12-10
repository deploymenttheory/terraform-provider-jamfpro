package jamf_cloud_distribution_service

import (
	"context"
	"time"

	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// dataSourceRead fetches the JCDS2 properties and files from Jamf Pro.
func dataSourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	var diags diag.Diagnostics

	files, _, err := client.JamfProAPI.Jcds.GetPackagesV1(ctx)
	if err != nil {
		return diag.FromErr(err)
	}

	fileList := make([]any, len(files))
	for i, file := range files {
		fileMap := map[string]any{
			"file_name": file.FileName,
			"length":    file.Length,
			"md5":       file.MD5,
			"region":    file.Region,
			"sha3":      file.SHA3,
		}
		fileList[i] = fileMap
	}

	if err := d.Set("files", fileList); err != nil {
		return diag.FromErr(err)
	}

	d.SetId(time.Now().UTC().String())

	return diags
}
