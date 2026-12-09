package static_user_group

import (
	"context"
	"fmt"
	"strconv"

	"github.com/deploymenttheory/go-api-sdk-jamfpro/sdk/jamfpro"
	commonerrors "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// dataSourceRead fetches a Jamf Pro static user group by name, or by ID when no name is given,
// and sets its details in the data source's state.
func dataSourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*jamfpro.Client)
	var diags diag.Diagnostics
	resourceID := d.Get("id").(string)
	name := d.Get("name").(string)

	if resourceID == "" && name == "" {
		return diag.FromErr(fmt.Errorf("%w: either 'id' or 'name' must be provided", commonerrors.ErrInvalidConfig))
	}

	var resource *jamfpro.ResourceUserGroup
	err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		var apiErr error
		if name != "" {
			resource, apiErr = client.GetUserGroupByName(name)
		} else {
			resource, apiErr = client.GetUserGroupByID(resourceID)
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
