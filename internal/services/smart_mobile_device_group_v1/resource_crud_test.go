package smart_mobile_device_group_v1

import (
	"context"
	"strconv"
	"testing"

	apiresponse "github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/client"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/mobile_device_groups"
	schemahelpers "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/schema/helpers"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
	"resty.dev/v3"
)

type fakeGroupSDK struct {
	err    error
	ctxErr error
	id     string
}

func (f *fakeGroupSDK) CreateSmartV1(ctx context.Context, _ *mobile_device_groups.RequestSmartMobileDeviceGroup) (*mobile_device_groups.CreateSmartResponse, *resty.Response, error) {
	f.ctxErr = ctx.Err()
	return nil, nil, f.err
}

func (f *fakeGroupSDK) GetSmartByIDV1(_ context.Context, id string) (*mobile_device_groups.ResourceSmartMobileDeviceGroup, *resty.Response, error) {
	f.id = id
	return nil, nil, f.err
}

func (f *fakeGroupSDK) UpdateSmartByIDV1(ctx context.Context, _ string, _ *mobile_device_groups.RequestSmartMobileDeviceGroup) (*mobile_device_groups.ResourceSmartMobileDeviceGroup, *resty.Response, error) {
	f.ctxErr = ctx.Err()
	return nil, nil, f.err
}

func (f *fakeGroupSDK) DeleteSmartByIDV1(_ context.Context, id string) (*resty.Response, error) {
	f.id = id
	return nil, f.err
}

func testResource(t *testing.T, code int) (*smartMobileDeviceGroupV1FrameworkResource, tfsdk.State) {
	t.Helper()
	r := NewSmartMobileDeviceGroupV1FrameworkResource().(*smartMobileDeviceGroupV1FrameworkResource)
	r.client = &fakeGroupSDK{err: &apiresponse.APIError{StatusCode: code}}
	var response resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &response)
	plan := tfsdk.Plan{Schema: response.Schema}
	model := smartMobileDeviceGroupV1ResourceModel{
		ID: types.StringValue("42"), Name: types.StringValue("tf-testing-mobile-missing"), Description: types.StringNull(),
		SiteID: types.StringValue("-1"), Criteria: types.ListNull(schemahelpers.ObjectType),
		Timeouts: timeouts.Value{Object: types.ObjectNull(map[string]attr.Type{
			"create": types.StringType, "read": types.StringType, "update": types.StringType, "delete": types.StringType,
		})},
	}
	require.False(t, plan.Set(context.Background(), &model).HasError())
	return r, tfsdk.State{Schema: response.Schema, Raw: plan.Raw}
}

func TestReadMissingGroupAndPermissionErrors(t *testing.T) {
	for _, code := range []int{404, 410, 403} {
		t.Run(strconv.Itoa(code), func(t *testing.T) {
			r, initial := testResource(t, code)
			response := resource.ReadResponse{State: initial}
			r.Read(context.Background(), resource.ReadRequest{State: initial}, &response)
			require.Equal(t, code != 403, response.State.Raw.IsNull())
			require.Equal(t, code == 403, response.Diagnostics.HasError())
		})
	}
}

func TestDeleteMissingGroup(t *testing.T) {
	r, initial := testResource(t, 404)
	response := resource.DeleteResponse{State: initial}
	r.Delete(context.Background(), resource.DeleteRequest{State: initial}, &response)
	require.False(t, response.Diagnostics.HasError(), "%v", response.Diagnostics)
	require.True(t, response.State.Raw.IsNull())
}

func TestExpiredTimeoutDoesNotCancelWrites(t *testing.T) {
	r, initial := testResource(t, 500)
	fake := r.client.(*fakeGroupSDK)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	plan := tfsdk.Plan(initial)

	fake.ctxErr = context.Canceled
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &resource.CreateResponse{State: initial})
	require.NoError(t, fake.ctxErr)

	fake.ctxErr = context.Canceled
	r.Update(ctx, resource.UpdateRequest{Plan: plan, State: initial}, &resource.UpdateResponse{State: initial})
	require.NoError(t, fake.ctxErr)
}

func TestReadAndDeleteEscapeID(t *testing.T) {
	r, initial := testResource(t, 404)
	fake := r.client.(*fakeGroupSDK)
	require.False(t, initial.SetAttribute(context.Background(), path.Root("id"), "4/2?").HasError())

	r.Read(context.Background(), resource.ReadRequest{State: initial}, &resource.ReadResponse{State: initial})
	require.Equal(t, "4%2F2%3F", fake.id)

	fake.id = ""
	r.Delete(context.Background(), resource.DeleteRequest{State: initial}, &resource.DeleteResponse{State: initial})
	require.Equal(t, "4%2F2%3F", fake.id)
}
