package smart_user_group

import (
	"encoding/xml"
	"fmt"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/smart_user_groups"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/shared/models"
	sharedschemas "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/shared_schemas"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// construct builds a RequestSmartUserGroup object from the provided schema data.
func construct(d *schema.ResourceData) (*smart_user_groups.RequestSmartUserGroup, error) {
	resource := &smart_user_groups.RequestSmartUserGroup{
		Name:             d.Get("name").(string),
		IsSmart:          true,
		IsNotifyOnChange: d.Get("is_notify_on_change").(bool),
		Criteria:         &smart_user_groups.CriteriaContainer{},
	}

	resource.Site = sharedschemas.ConstructSharedResourceSiteV2(d.Get("site_id").(int))

	criteria := d.Get("criteria").([]any)
	for _, criterion := range criteria {
		c := criterion.(map[string]any)
		resource.Criteria.Criterion = append(resource.Criteria.Criterion, models.SharedSubsetCriteria{
			Name:         c["name"].(string),
			Priority:     c["priority"].(int),
			AndOr:        c["and_or"].(string),
			SearchType:   c["search_type"].(string),
			Value:        c["value"].(string),
			OpeningParen: c["opening_paren"].(bool),
			ClosingParen: c["closing_paren"].(bool),
		})
	}
	resource.Criteria.Size = len(resource.Criteria.Criterion)

	resourceXML, err := xml.MarshalIndent(resource, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Jamf Pro Smart User Group '%s' to XML: %w", resource.Name, err)
	}

	log.Printf("[DEBUG] Constructed Jamf Pro Smart User Group XML:\n%s\n", string(resourceXML))

	return resource, nil
}
