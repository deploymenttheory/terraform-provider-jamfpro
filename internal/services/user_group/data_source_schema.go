package user_group

import (
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSourceJamfProUserGroups provides information about a specific Jamf Pro User Group by its ID or Name.
func DataSourceJamfProUserGroups() *schema.Resource {
	return &schema.Resource{
		DeprecationMessage: "This data source is superseded by jamfpro_smart_user_group and jamfpro_static_user_group, which each manage one kind of user group. It will be removed in a future release. Review the migration guide for more details: https://github.com/deploymenttheory/terraform-provider-jamfpro/blob/main/docs/resource-migration-guide.md",
		ReadContext:        dataSourceRead,
		Timeouts: &schema.ResourceTimeout{
			Read: schema.DefaultTimeout(30 * time.Second),
		},
		Schema: map[string]*schema.Schema{
			"id": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "The unique identifier of the Jamf Pro user group.",
			},
			"name": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The unique name of the Jamf Pro user group.",
			},
		},
	}
}
