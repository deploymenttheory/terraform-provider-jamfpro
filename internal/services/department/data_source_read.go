package department

import (
	"context"
	"fmt"
	"slices"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/departments"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// dataSourceRead fetches the details of a specific department from Jamf Pro using its unique ID.
func dataSourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	client := meta.(*clients.Clients).V2

	id := d.Get("id").(string)
	name := d.Get("name").(string)

	if id != "" && name != "" {
		return diag.Errorf("please provide either 'id' or 'name', not both")
	}

	var getFunc func() (*departments.ResourceDepartment, error)
	var identifier string

	switch {
	case id != "":
		getFunc = func() (*departments.ResourceDepartment, error) {
			resource, _, err := client.JamfProAPI.Departments.GetByIDV1(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("failed to get department by ID: %w", err)
			}
			return resource, nil
		}
		identifier = id
	case name != "":
		getFunc = func() (*departments.ResourceDepartment, error) {
			list, _, err := client.JamfProAPI.Departments.ListV1(ctx, nil)
			if err != nil {
				return nil, fmt.Errorf("failed to list departments: %w", err)
			}
			i := slices.IndexFunc(list.Results, func(r departments.ResourceDepartment) bool { return r.Name == name })
			if i < 0 {
				return nil, fmt.Errorf("%w: department with name '%s'", errors.ErrNotFound, name)
			}
			return &list.Results[i], nil
		}
		identifier = name
	default:
		return diag.Errorf("either 'id' or 'name' must be provided")
	}

	var resource *departments.ResourceDepartment
	err := retry.RetryContext(ctx, d.Timeout(schema.TimeoutRead), func() *retry.RetryError {
		var apiErr error
		resource, apiErr = getFunc()
		if apiErr != nil {
			return retry.RetryableError(apiErr)
		}
		return nil
	})

	if err != nil {
		return diag.FromErr(fmt.Errorf("failed to read Jamf Pro Department resource with identifier '%s' after retries: %w", identifier, err))
	}

	if resource == nil {
		d.SetId("")
		return diag.Errorf("the Jamf Pro Department resource was not found using identifier '%s'", identifier)
	}

	d.SetId(resource.ID)
	return updateState(d, resource)
}
