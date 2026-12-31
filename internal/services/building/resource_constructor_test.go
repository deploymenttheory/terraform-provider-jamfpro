package building

import (
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConstructSendsEmptyAddress(t *testing.T) {
	d := schema.TestResourceDataRaw(t, ResourceJamfProBuildings().Schema, map[string]any{"name": "HQ", "city": ""})

	resource, err := construct(d)
	require.NoError(t, err)
	body, err := json.Marshal(resource)
	require.NoError(t, err)

	assert.JSONEq(t, `{"name":"HQ","streetAddress1":"","streetAddress2":"","city":"","stateProvince":"","zipPostalCode":"","country":""}`, string(body))
}
