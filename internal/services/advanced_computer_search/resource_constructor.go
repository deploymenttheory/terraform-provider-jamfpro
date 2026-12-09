// advancedcomputersearches_resource.go
package advanced_computer_search

import (
	"encoding/xml"
	"fmt"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/advanced_computer_searches"
	sharedschemas "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/shared_schemas"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// constructJamfProAdvancedComputerSearch constructs an advanced computer search object for create and update operations.
func construct(d *schema.ResourceData) (*advanced_computer_searches.RequestAdvancedComputerSearch, error) {
	resource := &advanced_computer_searches.RequestAdvancedComputerSearch{
		Name:   d.Get("name").(string),
		ViewAs: d.Get("view_as").(string),
		Sort1:  d.Get("sort1").(string),
		Sort2:  d.Get("sort2").(string),
		Sort3:  d.Get("sort3").(string),
	}

	if v, ok := d.GetOk("criteria"); ok {
		resource.Criteria = constructAdvancedComputerSearchCriteria(v.([]any))
	}

	if v, ok := d.GetOk("display_fields"); ok {
		displayFieldsSet := v.(*schema.Set)
		for _, field := range displayFieldsSet.List() {
			resource.DisplayFields = append(resource.DisplayFields, advanced_computer_searches.DisplayField{Name: field.(string)})
		}
	}

	resource.Site = sharedschemas.ConstructSharedResourceSiteV2(d.Get("site_id").(int))

	resourceXML, err := xml.MarshalIndent(resource, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Jamf Pro Advanced Computer Search '%s' to XML: %w", resource.Name, err)
	}

	log.Printf("[DEBUG] Constructed Jamf Pro Advanced Computer Search XML:\n%s\n", string(resourceXML))

	return resource, nil
}

// constructAdvancedComputerSearchCriteria builds the criteria payload expected by the Jamf Pro API.
func constructAdvancedComputerSearchCriteria(criteriaList []any) advanced_computer_searches.CriteriaContainer {
	criteria := &advanced_computer_searches.CriteriaContainer{
		Size:      len(criteriaList),
		Criterion: []advanced_computer_searches.Criterion{},
	}

	for _, crit := range criteriaList {
		criterionMap := crit.(map[string]any)
		criterion := advanced_computer_searches.Criterion{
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
