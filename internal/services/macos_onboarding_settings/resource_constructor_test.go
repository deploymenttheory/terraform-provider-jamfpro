package macos_onboarding_settings

import (
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConstructSelfServiceEntityType(t *testing.T) {
	r := ResourceJamfProMacOSOnboardingSettings()
	validate := r.Schema["onboarding_items"].Elem.(*schema.Resource).Schema["self_service_entity_type"].ValidateFunc

	for _, entityType := range []string{"OS_X_POLICY", "OS_X_MAC_APP", "OS_X_CONFIGURATION_PROFILE"} {
		_, errs := validate(entityType, "self_service_entity_type")
		assert.Empty(t, errs, entityType)

		d := schema.TestResourceDataRaw(t, r.Schema, map[string]any{
			"enabled": true,
			"onboarding_items": []any{map[string]any{
				"entity_id": "1", "self_service_entity_type": entityType, "priority": 1,
			}},
		})

		resource, err := construct(d)
		require.NoError(t, err)
		body, err := json.Marshal(resource)
		require.NoError(t, err)
		assert.Contains(t, string(body), `"selfServiceEntityType":"`+entityType+`"`)
	}

	_, errs := validate("OS_X_CONFIG_PROFILE", "self_service_entity_type")
	assert.NotEmpty(t, errs)
}
