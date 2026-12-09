package static_user_group

import (
	"context"
	"fmt"
	"strconv"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/static_user_groups"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// dataSourceRead fetches a Jamf Pro static user group by name, or by ID when no name is given,
// and sets its details in the data source's state.
func dataSourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2
	var diags diag.Diagnostics
	resourceID := d.Get("id").(string)
	name := d.Get("name").(string)

	if resourceID == "" && name == "" {
		return diag.Errorf("either 'id' or 'name' must be provided")
	}

	var id int
	if name == "" {
		var err error
		id, err = strconv.Atoi(resourceID)
		if err != nil {
			return diag.FromErr(fmt.Errorf("failed to convert Static User Group id '%s' to int: %w", resourceID, err))
		}
	}

	var resource *static_user_groups.ResourceStaticUserGroup
	err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		var apiErr error
		if name != "" {
			resource, _, apiErr = client.ClassicAPI.StaticUserGroups.GetByName(ctx, name)
		} else {
			resource, _, apiErr = client.ClassicAPI.StaticUserGroups.GetByID(ctx, id)
		}
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		lookupMethod, lookupValue := "ID", resourceID
		if name != "" {
			lookupMethod, lookupValue = "name", name
		}
		return diag.FromErr(fmt.Errorf("failed to read Jamf Pro Static User Group with %s '%s' after retries: %w", lookupMethod, lookupValue, err))
	}

	if resource != nil {
		d.SetId(strconv.Itoa(resource.ID))
		if err := d.Set("name", resource.Name); err != nil {
			diags = append(diags, diag.FromErr(fmt.Errorf("error setting 'name' for Jamf Pro Static User Group with ID '%d': %w", resource.ID, err))...)
		}
	} else {
		d.SetId("")
	}

	return diags
}
