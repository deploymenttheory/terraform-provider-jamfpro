package macos_configuration_profile_plist_generator

import (
	"testing"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/macos_configuration_profiles"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/shared/models"
	plistutil "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/plist"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"
)

func TestUpdateStateWithoutScope(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceSchema().Schema, setFixture())
	payloads, err := plistutil.ConvertHCLToPlist(d)
	require.NoError(t, err)

	resp := &macos_configuration_profiles.Resource{
		General: macos_configuration_profiles.SubsetGeneral{
			Name:     "no-scope",
			Payloads: payloads,
			Site:     &models.SharedResourceSite{ID: -1},
			Category: &models.SharedResourceCategory{ID: -1},
		},
	}
	require.False(t, updateState(d, resp).HasError())
	require.Equal(t, false, d.Get("scope.0.all_computers"))
}
