package mobile_device_application

import (
	"testing"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/mobile_device_applications"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/shared/models"
)

func TestUpdateStateVPPAndIcon(t *testing.T) {
	d := ResourceJamfProMobileDeviceApplication().TestResourceData()
	resp := &mobile_device_applications.Resource{
		General: mobile_device_applications.SubsetGeneral{
			Site:     &models.SharedResourceSite{},
			Category: &models.SharedResourceCategory{},
			Icon:     mobile_device_applications.SubsetIcon{ID: 7, Name: "a.png"},
		},
		VPP: &mobile_device_applications.SubsetVPP{VPPAdminAccountID: -1},
	}

	if diags := updateState(d, resp); diags.HasError() {
		t.Fatal(diags)
	}
	if got := d.Get("vpp.0.vpp_admin_account_id"); got != -1 {
		t.Errorf("vpp_admin_account_id = %v, want -1", got)
	}

	// A response with no icon leaves the one in state.
	resp.General.Icon = mobile_device_applications.SubsetIcon{}
	if diags := updateState(d, resp); diags.HasError() {
		t.Fatal(diags)
	}
	if got := d.Get("icon.0.id"); got != 7 {
		t.Errorf("icon.0.id = %v, want 7", got)
	}
}
