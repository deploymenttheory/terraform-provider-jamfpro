package smart_computer_group_v2

import (
	"context"
	apiresponse "github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/client"

	"strconv"
	"testing"
	"time"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/smart_computer_groups"
	schemahelpers "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/schema/helpers"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
	"resty.dev/v3"
)

type fakeGroupSDK struct {
	group     *smart_computer_groups.ResourceSmartGroup
	stale     []*smart_computer_groups.ResourceSmartGroup
	readErr   error
	deleteErr error
	reads     int
	writes    int
	deadline  bool
}

// groupFromRequest returns what a read would give back after a write of request.
func groupFromRequest(request *smart_computer_groups.RequestSmartGroup) *smart_computer_groups.ResourceSmartGroup {
	return &smart_computer_groups.ResourceSmartGroup{Name: request.Name, Description: request.Description, SiteId: *request.SiteId, Criteria: request.Criteria}
}

func (f *fakeGroupSDK) GetByID(ctx context.Context, _ string) (*smart_computer_groups.ResourceSmartGroup, *resty.Response, error) {
	f.reads++
	_, f.deadline = ctx.Deadline()
	if len(f.stale) > 0 {
		group := f.stale[0]
		f.stale = f.stale[1:]
		return group, nil, nil
	}
	return f.group, nil, f.readErr
}

func (f *fakeGroupSDK) Create(ctx context.Context, input *smart_computer_groups.RequestSmartGroup) (*smart_computer_groups.CreateResponse, *resty.Response, error) {
	f.writes++
	_, f.deadline = ctx.Deadline()
	f.group = groupFromRequest(input)
	return &smart_computer_groups.CreateResponse{ID: "42"}, nil, nil
}

func (f *fakeGroupSDK) UpdateByID(ctx context.Context, _ string, input *smart_computer_groups.RequestSmartGroup) (*smart_computer_groups.ResourceSmartGroup, *resty.Response, error) {
	f.writes++
	_, f.deadline = ctx.Deadline()
	f.group = groupFromRequest(input)
	return f.group, nil, nil
}

func (f *fakeGroupSDK) DeleteByID(ctx context.Context, _ string) (*resty.Response, error) {
	_, f.deadline = ctx.Deadline()
	return nil, f.deleteErr
}

func testResource(t *testing.T, sdk *fakeGroupSDK) (*smartComputerGroupV2FrameworkResource, schema.Schema) {
	t.Helper()
	r := NewSmartComputerGroupV2FrameworkResource().(*smartComputerGroupV2FrameworkResource)
	r.client, r.pollInterval = sdk, time.Nanosecond
	var response resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &response)
	return r, response.Schema
}

func testModel(t *testing.T, value string) smartComputerGroupV2ResourceModel {
	t.Helper()
	criteria, diags := schemahelpers.Flatten(context.Background(), []smartComputerGroupV2CriteriaDataModel{{
		Name: types.StringValue("Packages Installed by Jamf Pro"), Priority: types.Int64Value(0),
		AndOr: types.StringValue("and"), SearchType: types.StringValue("does not have"), Value: types.StringValue(value),
		OpeningParen: types.BoolValue(false), ClosingParen: types.BoolValue(false),
	}})
	require.False(t, diags.HasError(), "%v", diags)
	return smartComputerGroupV2ResourceModel{
		ID: types.StringValue("42"), Name: types.StringValue("tf-testing-smart-v2"),
		Description: types.StringNull(), SiteID: types.StringValue("-1"), Criteria: criteria,
		Timeouts: timeouts.Value{Object: types.ObjectNull(timeoutTypes())},
	}
}

func timeoutTypes() map[string]attr.Type {
	return map[string]attr.Type{"create": types.StringType, "read": types.StringType, "update": types.StringType, "delete": types.StringType}
}

func testPlan(t *testing.T, definition schema.Schema, data smartComputerGroupV2ResourceModel) tfsdk.Plan {
	t.Helper()
	plan := tfsdk.Plan{Schema: definition}
	require.False(t, plan.Set(context.Background(), &data).HasError())
	return plan
}

func TestUpdatePreservesPlannedTimeouts(t *testing.T) {
	for _, removing := range []bool{false, true} {
		t.Run(strconv.FormatBool(removing), func(t *testing.T) {
			prior := testModel(t, "old.pkg")
			plan := testModel(t, "new.pkg")
			configured := timeouts.Value{Object: types.ObjectValueMust(timeoutTypes(), map[string]attr.Value{
				"create": types.StringValue("300s"), "read": types.StringValue("300s"),
				"update": types.StringValue("300s"), "delete": types.StringNull(),
			})}
			if removing {
				prior.Timeouts = configured
			} else {
				plan.Timeouts = configured
			}
			sdk := &fakeGroupSDK{}
			r, definition := testResource(t, sdk)
			before := testPlan(t, definition, prior)
			initial := tfsdk.State{Schema: definition, Raw: before.Raw}
			response := resource.UpdateResponse{State: initial}
			r.Update(context.Background(), resource.UpdateRequest{Plan: testPlan(t, definition, plan), State: initial}, &response)
			require.False(t, response.Diagnostics.HasError(), "%v", response.Diagnostics)
			var got smartComputerGroupV2ResourceModel
			require.False(t, response.State.Get(context.Background(), &got).HasError())
			require.True(t, plan.Timeouts.Equal(got.Timeouts), "Update returned prior timeouts instead of planned values")
			require.True(t, sdk.deadline)
		})
	}
}

func TestReadMissingGroupAndPermissionErrors(t *testing.T) {
	for _, code := range []int{404, 410, 403} {
		t.Run(strconv.Itoa(code), func(t *testing.T) {
			sdk := &fakeGroupSDK{readErr: &apiresponse.APIError{StatusCode: code}}
			r, definition := testResource(t, sdk)
			before := testPlan(t, definition, testModel(t, "example.pkg"))
			initial := tfsdk.State{Schema: definition, Raw: before.Raw}
			response := resource.ReadResponse{State: initial}
			r.Read(context.Background(), resource.ReadRequest{State: initial}, &response)
			require.Equal(t, code != 403, response.State.Raw.IsNull())
			require.Equal(t, code == 403, response.Diagnostics.HasError())
		})
	}
}
func TestDeleteAlreadyMissingGroup(t *testing.T) {
	sdk := &fakeGroupSDK{deleteErr: &apiresponse.APIError{StatusCode: 404}}
	r, definition := testResource(t, sdk)
	before := testPlan(t, definition, testModel(t, "example.pkg"))
	initial := tfsdk.State{Schema: definition, Raw: before.Raw}
	response := resource.DeleteResponse{State: initial}
	r.Delete(context.Background(), resource.DeleteRequest{State: initial}, &response)
	require.False(t, response.Diagnostics.HasError(), "%v", response.Diagnostics)
	require.True(t, response.State.Raw.IsNull())
}
