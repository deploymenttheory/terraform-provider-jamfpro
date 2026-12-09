package smart_computer_group_v3

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	apiresponse "github.com/deploymenttheory/go-api-http-client/response"
	classic_computer_groups "github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/classic_api/computer_groups"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/client"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/computer_groups"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/groups"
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
	group       *computer_groups.ResourceSmartGroupV3
	stale       []*computer_groups.ResourceSmartGroupV3
	modernErr   error
	patchErr    error
	readErr     error
	deleteErr   error
	events      []string
	classicBody *classic_computer_groups.RequestComputerGroup
}

var errTestPatchPermission = errors.New("description permission denied")

func asResource(input *computer_groups.RequestSmartGroupV3) *computer_groups.ResourceSmartGroupV3 {
	return &computer_groups.ResourceSmartGroupV3{
		Name: input.Name, Description: input.Description, SiteID: input.SiteID, Criteria: input.Criteria,
	}
}

func (f *fakeGroupSDK) GetSmartByIDV3(
	_ context.Context, _ string,
) (*computer_groups.ResourceSmartGroupV3, *resty.Response, error) {
	f.events = append(f.events, "read")
	if len(f.stale) > 0 {
		got := f.stale[0]
		f.stale = f.stale[1:]
		return got, nil, nil
	}
	return f.group, nil, f.readErr
}

func (f *fakeGroupSDK) CreateSmartV3(
	_ context.Context, input *computer_groups.RequestSmartGroupV3,
) (*computer_groups.CreateSmartResponse, *resty.Response, error) {
	f.events = append(f.events, "v3 create")
	if f.modernErr != nil {
		return nil, nil, f.modernErr
	}
	f.group = asResource(input)
	return &computer_groups.CreateSmartResponse{ID: "42"}, nil, nil
}

func (f *fakeGroupSDK) UpdateSmartByIDV3(
	_ context.Context, _ string, input *computer_groups.RequestSmartGroupV3,
) (*computer_groups.ResourceSmartGroupV3, *resty.Response, error) {
	f.events = append(f.events, "v3 update")
	if f.modernErr != nil {
		return nil, nil, f.modernErr
	}
	f.group = asResource(input)
	return f.group, nil, nil
}

func (f *fakeGroupSDK) DeleteSmartByIDV3(_ context.Context, _ string) (*resty.Response, error) {
	f.events = append(f.events, "v3 delete")
	if f.deleteErr == nil {
		f.readErr = &client.APIError{StatusCode: 404}
	}
	return nil, f.deleteErr
}

func (f *fakeGroupSDK) Create(
	_ context.Context, input *classic_computer_groups.RequestComputerGroup,
) (*classic_computer_groups.CreateUpdateResponse, *resty.Response, error) {
	f.events = append(f.events, "classic create")
	f.saveClassic(input)
	return &classic_computer_groups.CreateUpdateResponse{ID: 42}, nil, nil
}

func (f *fakeGroupSDK) UpdateByID(
	_ context.Context, _ int, input *classic_computer_groups.RequestComputerGroup,
) (*classic_computer_groups.CreateUpdateResponse, *resty.Response, error) {
	f.events = append(f.events, "classic update")
	f.saveClassic(input)
	return &classic_computer_groups.CreateUpdateResponse{ID: 42}, nil, nil
}

func (f *fakeGroupSDK) saveClassic(input *classic_computer_groups.RequestComputerGroup) {
	f.classicBody = input
	description := ""
	if f.group != nil {
		description = f.group.Description
	}
	site := strconv.Itoa(input.Site.ID)
	f.group = &computer_groups.ResourceSmartGroupV3{Name: input.Name, Description: description, SiteID: site}
	for _, criterion := range input.Criteria.Criterion {
		f.group.Criteria = append(f.group.Criteria, computer_groups.CriterionV3(criterion))
	}
}

func (f *fakeGroupSDK) ListV2(_ context.Context, _ map[string]string) (*groups.ListResponse, *resty.Response, error) {
	f.events = append(f.events, "platform ID")
	return &groups.ListResponse{Results: []groups.ResourceGroup{
		{GroupJamfProId: "42", GroupPlatformId: "platform-uuid", GroupType: "COMPUTER"},
	}}, nil, nil
}

func (f *fakeGroupSDK) UpdateByIDV2(
	_ context.Context, id string, input *groups.RequestUpdateGroupV2,
) (*groups.ResourceGroup, *resty.Response, error) {
	f.events = append(f.events, "description patch")
	if id != "platform-uuid" {
		panic("description must use the Platform ID")
	}
	if f.patchErr != nil {
		return nil, nil, f.patchErr
	}
	f.group.Description = input.GroupDescription
	return &groups.ResourceGroup{}, nil, nil
}

func testResource(t *testing.T, sdk *fakeGroupSDK) (*smartComputerGroupV3FrameworkResource, schema.Schema) {
	t.Helper()
	r := NewSmartComputerGroupV3FrameworkResource().(*smartComputerGroupV3FrameworkResource)
	r.client, r.classic, r.groups = sdk, sdk, sdk
	r.pollInterval, r.deleteConfirmationTimeout = time.Nanosecond, 100*time.Millisecond
	var response resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &response)
	return r, response.Schema
}

func testModel(t *testing.T) smartComputerGroupV3ResourceModel {
	t.Helper()
	criteria, diags := schemahelpers.Flatten(context.Background(), []criterionModel{{
		Name: types.StringValue("Serial Number"), Priority: types.Int64Value(0),
		AndOr: types.StringValue("and"), SearchType: types.StringValue("is"),
		Value: types.StringValue("tf-testing-no-match"), OpeningParen: types.BoolValue(false), ClosingParen: types.BoolValue(false),
	}})
	require.False(t, diags.HasError(), "%v", diags)
	timeoutTypes := map[string]attr.Type{
		"create": types.StringType, "read": types.StringType, "update": types.StringType, "delete": types.StringType,
	}
	timeoutValues := map[string]attr.Value{
		"create": types.StringValue("5m"), "read": types.StringNull(),
		"update": types.StringValue("4m"), "delete": types.StringNull(),
	}
	return smartComputerGroupV3ResourceModel{
		ID: types.StringValue("42"), Name: types.StringValue("tf-testing-smart-v3"),
		Description: types.StringValue("description"), SiteID: types.StringValue("-1"), Criteria: criteria,
		Timeouts: timeouts.Value{Object: types.ObjectValueMust(timeoutTypes, timeoutValues)},
	}
}

func testPlan(t *testing.T, definition schema.Schema, data smartComputerGroupV3ResourceModel) tfsdk.Plan {
	t.Helper()
	plan := tfsdk.Plan{Schema: definition}
	diags := plan.Set(context.Background(), &data)
	require.False(t, diags.HasError(), "%v", diags)
	return plan
}

// TODO(sdk-v2): client.APIError in go-sdk-jamfpro-v2 v0.18.0 has no Errors list, so the refusal stays on the old type.
func refusal() error {
	return &apiresponse.APIError{StatusCode: 400, Errors: []apiresponse.Errors{{
		Code: "INVALID_FIELD", Description: "The operator has is not valid for extension attribute Notes",
	}}}
}

func TestCreateRecordsGroupAndTimeouts(t *testing.T) {
	sdk := &fakeGroupSDK{}
	r, definition := testResource(t, sdk)
	plan := testModel(t)
	response := resource.CreateResponse{State: tfsdk.State{Schema: definition}}
	r.Create(context.Background(), resource.CreateRequest{Plan: testPlan(t, definition, plan)}, &response)
	require.False(t, response.Diagnostics.HasError(), "%v", response.Diagnostics)
	var got smartComputerGroupV3ResourceModel
	require.False(t, response.State.Get(context.Background(), &got).HasError())
	require.Equal(t, "42", got.ID.ValueString())
	require.True(t, plan.Timeouts.Equal(got.Timeouts))
	require.Equal(t, []string{"v3 create", "read"}, sdk.events)
}

func TestUpdateFallbackWaitsBeforeDescriptionPatch(t *testing.T) {
	prior := testModel(t)
	old, diags := constructResource(context.Background(), &prior)
	require.False(t, diags.HasError())
	sdk := &fakeGroupSDK{group: asResource(old), stale: []*computer_groups.ResourceSmartGroupV3{asResource(old)}, modernErr: refusal()}
	r, definition := testResource(t, sdk)
	plan := prior
	plan.Name, plan.Description = types.StringValue("renamed"), types.StringValue("")
	before := testPlan(t, definition, prior)
	response := resource.UpdateResponse{State: tfsdk.State{Schema: definition, Raw: before.Raw}}
	r.Update(context.Background(), resource.UpdateRequest{
		Plan: testPlan(t, definition, plan), State: tfsdk.State{Schema: definition, Raw: before.Raw},
	}, &response)
	require.False(t, response.Diagnostics.HasError(), "%v", response.Diagnostics)
	require.Equal(t, []string{"v3 update", "classic update", "read", "read", "platform ID", "description patch", "read"}, sdk.events)
	require.Equal(t, "renamed", sdk.classicBody.Name)
	require.Equal(t, -1, sdk.classicBody.Site.ID)
	require.Len(t, sdk.classicBody.Criteria.Criterion, 1)
	require.Nil(t, sdk.classicBody.Computers)
	var got smartComputerGroupV3ResourceModel
	require.False(t, response.State.Get(context.Background(), &got).HasError())
	require.Equal(t, "", got.Description.ValueString())
	require.True(t, plan.Timeouts.Equal(got.Timeouts))
}

func TestCreateFallbackPatchFailureRetainsID(t *testing.T) {
	sdk := &fakeGroupSDK{modernErr: refusal(), patchErr: errTestPatchPermission}
	r, definition := testResource(t, sdk)
	response := resource.CreateResponse{State: tfsdk.State{Schema: definition}}
	r.Create(context.Background(), resource.CreateRequest{Plan: testPlan(t, definition, testModel(t))}, &response)
	require.True(t, response.Diagnostics.HasError())
	var got smartComputerGroupV3ResourceModel
	require.False(t, response.State.Get(context.Background(), &got).HasError())
	require.Equal(t, "42", got.ID.ValueString())
	require.Equal(t, "", got.Description.ValueString())
}

func TestReadMissingGroupAndPermissionErrors(t *testing.T) {
	for _, code := range []int{404, 403} {
		t.Run(strconv.Itoa(code), func(t *testing.T) {
			sdk := &fakeGroupSDK{readErr: &client.APIError{StatusCode: code}}
			r, definition := testResource(t, sdk)
			before := testPlan(t, definition, testModel(t))
			initial := tfsdk.State{Schema: definition, Raw: before.Raw}
			response := resource.ReadResponse{State: initial}
			r.Read(context.Background(), resource.ReadRequest{State: initial}, &response)
			require.Equal(t, code == 404, response.State.Raw.IsNull())
			require.Equal(t, code == 403, response.Diagnostics.HasError())
		})
	}
}

func TestDeleteAlreadyMissingGroup(t *testing.T) {
	sdk := &fakeGroupSDK{deleteErr: &client.APIError{StatusCode: 404}}
	r, definition := testResource(t, sdk)
	before := testPlan(t, definition, testModel(t))
	initial := tfsdk.State{Schema: definition, Raw: before.Raw}
	response := resource.DeleteResponse{State: initial}
	r.Delete(context.Background(), resource.DeleteRequest{State: initial}, &response)
	require.False(t, response.Diagnostics.HasError(), "%v", response.Diagnostics)
	require.True(t, response.State.Raw.IsNull())
}
