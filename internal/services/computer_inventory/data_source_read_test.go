package computer_inventory

import (
	"testing"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/computer_inventory"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetSectionsRemovedInV4(t *testing.T) {
	d := schema.TestResourceDataRaw(t, DataSourceJamfProComputerInventory().Schema, map[string]any{})

	// last_reported_ip is the v1 value, not v4's lastReportedIpV4.
	require.NoError(t, setGeneralSection(d, computer_inventory.ComputerInventorySubsetGeneralV4{LastReportedIpV4: "192.0.2.2"}, "192.0.2.1"))
	require.NoError(t, setPluginsSection(d, []computer_inventory.ComputerInventorySubsetPlugin{{Name: "p", Version: "1", Path: "/p"}}))
	require.NoError(t, setFontsSection(d, []computer_inventory.ComputerInventorySubsetFont{{Name: "f", Version: "2", Path: "/f"}}))

	assert.Equal(t, "192.0.2.1", d.Get("general.0.last_reported_ip"))
	assert.Equal(t, []any{map[string]any{"name": "p", "version": "1", "path": "/p"}}, d.Get("plugins"))
	assert.Equal(t, []any{map[string]any{"name": "f", "version": "2", "path": "/f"}}, d.Get("fonts"))
}
