package smart_mobile_device_group_v1

import (
	"context"
	"testing"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/mobile_device_groups"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"resty.dev/v3"
)

func TestFindByNameSendsServerFilter(t *testing.T) {
	var query map[string]string
	list := func(_ context.Context, q map[string]string) (*mobile_device_groups.ListSmartResponse, *resty.Response, error) {
		query = q
		return &mobile_device_groups.ListSmartResponse{Results: []mobile_device_groups.ResourceSmartMobileDeviceGroup{
			{ID: "1", Name: "other"}, {ID: "2", Name: `a"b*`},
		}}, nil, nil
	}

	matches, err := findByName(context.Background(), list, `a"b*`)

	require.NoError(t, err)
	assert.Equal(t, map[string]string{"filter": `groupName=="a"b*"`}, query)
	assert.Equal(t, "1", matches[0].ID, "the first result wins, whatever its name")
}
