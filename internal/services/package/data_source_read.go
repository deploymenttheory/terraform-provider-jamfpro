package packages

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/packages"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	var diags diag.Diagnostics

	resourceID := d.Get("id").(string)
	name := d.Get("package_name").(string)

	if resourceID == "" && name == "" {
		return diag.Errorf("either 'id' or 'package_name' must be provided")
	}

	var resource *packages.ResourcePackage
	err := retry.RetryContext(ctx, 10*time.Second, func() *retry.RetryError {
		var apiErr error

		if name != "" {
			var list *packages.ListResponse
			list, _, apiErr = client.JamfProAPI.Packages.ListV1(ctx, nil)
			if apiErr == nil {
				i := slices.IndexFunc(list.Results, func(p packages.ResourcePackage) bool { return p.PackageName == name })
				if i == -1 {
					apiErr = fmt.Errorf("%w: package with name %q", errors.ErrNotFound, name)
				} else {
					resource = &list.Results[i]
				}
			}
		} else {
			resource, _, apiErr = client.JamfProAPI.Packages.GetByIDV1(ctx, resourceID)
		}

		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	warnIfNotfound := d.Get("warn_if_not_found").(bool)

	if err != nil {
		lookupMethod := "ID"
		lookupValue := resourceID
		if name != "" {
			lookupMethod = "name"
			lookupValue = name
		}

		if warnIfNotfound {
			return append(diags, diag.Diagnostic{
				Severity: diag.Warning,
				Summary:  fmt.Sprintf("Package at %v not found", lookupValue),
				Detail:   fmt.Sprintf("Not erroring due to warn_if_not_found enabled\nerr: %v", err),
			})
		}

		return diag.FromErr(fmt.Errorf("failed to read Jamf Pro Package with %s '%s' after retries: %w", lookupMethod, lookupValue, err))
	}

	if resource == nil {
		d.SetId("")
		return diag.Errorf(" the Jamf Pro Package cannot be found")
	}

	d.SetId(resource.ID)
	return updateState(d, resource)
}
