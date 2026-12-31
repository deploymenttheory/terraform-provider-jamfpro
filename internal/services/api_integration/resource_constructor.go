// apiintegrations_data_object.go
package api_integration

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/api_integrations"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/errors"
)

// constructJamfProApiIntegration constructs a ResourceApiIntegration object from the provided schema data and serializes it to JSON.
func construct(d *schema.ResourceData) (*api_integrations.RequestApiIntegration, error) {
	resource := &api_integrations.RequestApiIntegration{
		DisplayName:                d.Get("display_name").(string),
		AccessTokenLifetimeSeconds: d.Get("access_token_lifetime_seconds").(int),
	}

	// False is left out, as the provider always has.
	if d.Get("enabled").(bool) {
		resource.Enabled = new(true)
	}

	if v, ok := d.GetOk("authorization_scopes"); ok {
		scopesList := v.(*schema.Set).List()
		authorizationScopes := make([]string, len(scopesList))
		for i, scope := range scopesList {
			scopeStr, ok := scope.(string)
			if !ok {
				return nil, fmt.Errorf("%w: failed to assert authorization scope to string", errors.ErrInternal)
			}
			authorizationScopes[i] = scopeStr
		}
		resource.AuthorizationScopes = authorizationScopes
	}

	resourceJSON, err := json.MarshalIndent(resource, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Jamf Pro Api Integration '%s' to JSON: %w", resource.DisplayName, err)
	}

	log.Printf("[DEBUG] Constructed Jamf Pro Api Integration JSON:\n%s\n", string(resourceJSON))

	return resource, nil
}
