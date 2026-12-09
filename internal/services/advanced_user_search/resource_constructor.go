// advancedusersearches_object.go
package advanced_user_search

import (
	"encoding/xml"
	"fmt"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/advanced_user_searches"
	sharedschemas "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/shared_schemas"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// construct constructs an advanced user search object for create and update operations.
func construct(d *schema.ResourceData) (*advanced_user_searches.RequestAdvancedUserSearch, error) {
	resource := &advanced_user_searches.RequestAdvancedUserSearch{
		Name: d.Get("name").(string),
	}

	if v, ok := d.GetOk("criteria"); ok {
		resource.Criteria = constructAdvancedUserSearchCriteria(v.([]any))
	}

	if v, ok := d.GetOk("display_fields"); ok {
		displayFieldsSet := v.(*schema.Set)
		for _, field := range displayFieldsSet.List() {
			resource.DisplayFields = append(resource.DisplayFields, advanced_user_searches.DisplayField{Name: field.(string)})
		}
	}

	resource.Site = sharedschemas.ConstructSharedResourceSiteV2(d.Get("site_id").(int))

	resourceXML, err := xml.MarshalIndent(resource, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Jamf Pro Advanced User Search '%s' to XML: %w", resource.Name, err)
	}

	log.Printf("[DEBUG] Constructed Jamf Pro Advanced User Search XML:\n%s\n", string(resourceXML))

	return resource, nil
}

// constructAdvancedUserSearchCriteria builds the Jamf Pro payload for criteria blocks.
func constructAdvancedUserSearchCriteria(criteriaList []any) advanced_user_searches.CriteriaContainer {
	criteria := &advanced_user_searches.CriteriaContainer{
		Size:      len(criteriaList),
		Criterion: []advanced_user_searches.Criterion{},
	}

	for _, crit := range criteriaList {
		criterionMap := crit.(map[string]any)
		criterion := advanced_user_searches.Criterion{
			Name:         criterionMap["name"].(string),
			Priority:     criterionMap["priority"].(int),
			AndOr:        criterionMap["and_or"].(string),
			SearchType:   criterionMap["search_type"].(string),
			Value:        criterionMap["value"].(string),
			OpeningParen: criterionMap["opening_paren"].(bool),
			ClosingParen: criterionMap["closing_paren"].(bool),
		}
		criteria.Criterion = append(criteria.Criterion, criterion)
	}

	return *criteria
}
