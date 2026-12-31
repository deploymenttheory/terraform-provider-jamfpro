package app_installer

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/constants"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/app_installers"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/mocks"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConstructSendsUnsetSettings(t *testing.T) {
	dir := t.TempDir()
	titles := []byte(`{"totalCount":1,"results":[{"id":"1","titleName":"Example App"}]}`)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "titles.json"), titles, 0o600))
	mock := mocks.NewGenericMock(mocks.GenericMockConfig{FixtureDir: dir})
	mock.Register("GET", constants.EndpointJamfProAppInstallersTitlesV1, 200, "titles.json")
	client := &jamfpro.Client{JamfProAPI: &jamfpro.JamfProAPIClient{AppInstallers: app_installers.NewAppInstallers(mock)}}
	d := schema.TestResourceDataRaw(t, ResourceJamfProAppInstallers().Schema, map[string]any{"app_title_name": "Example App"})

	resource, err := construct(context.Background(), d, client)
	require.NoError(t, err)
	raw, err := json.Marshal(resource)
	require.NoError(t, err)
	var body map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &body))

	assert.JSONEq(t, `{"relaunch":null}`, string(body["notificationSettings"]))
	assert.JSONEq(t, `{"includeInFeaturedCategory":null,"includeInComplianceCategory":null,"forceViewDescription":null}`, string(body["selfServiceSettings"]))
}
