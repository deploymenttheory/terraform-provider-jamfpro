package computer_extension_attribute

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/computer_extension_attributes"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	commonerrors "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var (
	errIDOrNameRequired                 = errors.New("either 'id' or 'name' must be provided")
	errReadComputerExtensionAttribute   = errors.New("failed to read Jamf Pro Computer Extension Attribute after retries")
	errComputerExtensionAttributeAbsent = errors.New("the Jamf Pro Computer Extension Attribute was not found")
)

// dataSourceRead fetches the details of a specific computer extension attribute
func dataSourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2

	resourceID := d.Get("id").(string)
	name := d.Get("name").(string)

	if resourceID == "" && name == "" {
		return diag.FromErr(errIDOrNameRequired)
	}

	var resource *computer_extension_attributes.ResourceComputerExtensionAttribute
	err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		var apiErr error

		if name != "" {
			var list *computer_extension_attributes.ListResponse
			list, _, apiErr = client.JamfProAPI.ComputerExtensionAttributes.ListV1(ctx, nil)
			if apiErr == nil {
				i := slices.IndexFunc(list.Results, func(r computer_extension_attributes.ResourceComputerExtensionAttribute) bool {
					return r.Name == name
				})
				if i < 0 {
					apiErr = fmt.Errorf("%w: computer extension attribute with name %q", commonerrors.ErrNotFound, name)
				} else {
					resource = &list.Results[i]
				}
			}
		} else {
			resource, _, apiErr = client.JamfProAPI.ComputerExtensionAttributes.GetByIDV1(ctx, resourceID)
		}

		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		lookupMethod := "ID"
		lookupValue := resourceID
		if name != "" {
			lookupMethod = "name"
			lookupValue = name
		}
		joinedErr := errors.Join(errReadComputerExtensionAttribute, err)
		return diag.FromErr(fmt.Errorf("%w with %s %q", joinedErr, lookupMethod, lookupValue))
	}

	if resource == nil {
		d.SetId("")
		return diag.FromErr(errComputerExtensionAttributeAbsent)
	}

	d.SetId(resource.ID)
	return updateState(d, resource)
}
