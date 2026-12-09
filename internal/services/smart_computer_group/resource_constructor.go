// smartcomputergroup_object.go
package smart_computer_group

import (
	"encoding/xml"
	"fmt"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/computer_groups"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/shared/models"
	sharedschemas "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/shared_schemas"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// constructJamfProSmartComputerGroup constructs a ResourceComputerGroup object from the provided schema data.
func construct(d *schema.ResourceData) (*computer_groups.RequestComputerGroup, error) {
	resource := &computer_groups.RequestComputerGroup{
		Name:    d.Get("name").(string),
		IsSmart: true,
	}

	resource.Site = sharedschemas.ConstructSharedResourceSiteV2(d.Get("site_id").(int))

	if v, ok := d.GetOk("criteria"); ok {
		resource.Criteria = constructComputerGroupSubsetContainerCriteria(v.([]any))
	}

	resourceXML, err := xml.MarshalIndent(resource, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Jamf Pro Computer Group '%s' to XML: %w", resource.Name, err)
	}

	log.Printf("[DEBUG] Constructed Jamf Pro Computer Group XML:\n%s\n", string(resourceXML))

	return resource, nil
}

// constructComputerGroupSubsetContainerCriteria constructs a ComputerGroupSubsetContainerCriteria object from the provided schema data.
func constructComputerGroupSubsetContainerCriteria(criteriaList []any) *computer_groups.CriteriaContainer {
	criteria := &computer_groups.CriteriaContainer{
		Size:      len(criteriaList),
		Criterion: []models.SharedSubsetCriteria{},
	}

	for _, item := range criteriaList {
		criterionData := item.(map[string]any)
		criterion := models.SharedSubsetCriteria{
			Name:         criterionData["name"].(string),
			Priority:     criterionData["priority"].(int),
			AndOr:        criterionData["and_or"].(string),
			SearchType:   criterionData["search_type"].(string),
			Value:        criterionData["value"].(string),
			OpeningParen: criterionData["opening_paren"].(bool),
			ClosingParen: criterionData["closing_paren"].(bool),
		}
		criteria.Criterion = append(criteria.Criterion, criterion)
	}

	return criteria
}
