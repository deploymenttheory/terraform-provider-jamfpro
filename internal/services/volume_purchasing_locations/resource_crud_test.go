package volume_purchasing_locations

import (
	"context"
	"net/http"
	"testing"

	vpl "github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/volume_purchasing_locations"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/volume_purchasing_locations/mocks"
)

// A failed reclaim must fail the create or update itself, so that it is retried.
func TestReclaimIsPartOfCreateAndUpdate(t *testing.T) {
	for _, test := range []struct {
		status int
		errMsg string
		ok     bool
	}{
		{status: http.StatusAccepted, ok: true},
		{status: http.StatusOK},
		{status: http.StatusInternalServerError, errMsg: "boom"},
	} {
		mock := mocks.NewVolumePurchasingLocationsMock()
		path := "/api/v1/volume-purchasing-locations"
		mock.RegisterRawBody("POST", path, http.StatusCreated, []byte(`{"id":"1"}`))
		mock.RegisterRawBody("PATCH", path+"/1", http.StatusOK, []byte(`{"id":"1"}`))
		if test.errMsg != "" {
			mock.RegisterError("POST", path+"/1/reclaim", test.status, "", test.errMsg)
		} else {
			mock.RegisterRawBody("POST", path+"/1/reclaim", test.status, nil)
		}
		api := vpl.NewVolumePurchasingLocations(mock)
		request := &vpl.RequestVolumePurchasingLocation{ServiceToken: "token"}

		created, _, err := createAndReclaim(api)(context.Background(), request)
		if (err == nil) != test.ok || (created != nil) != test.ok {
			t.Errorf("create, reclaim %d: got %v, %v", test.status, created, err)
		}
		updated, _, err := updateAndReclaim(api)(context.Background(), "1", request)
		if (err == nil) != test.ok || (updated != nil) != test.ok {
			t.Errorf("update, reclaim %d: got %v, %v", test.status, updated, err)
		}
	}
}
