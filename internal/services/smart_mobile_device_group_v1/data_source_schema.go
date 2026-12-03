package smart_mobile_device_group_v1

import (
	"context"
	"fmt"

	"github.com/deploymenttheory/go-api-sdk-jamfpro/sdk/jamfpro"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	commonschema "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/schema"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &smartMobileDeviceGroupV1FrameworkDataSource{}

// smartMobileDeviceGroupV1FrameworkDataSource defines the data source implementation.
type smartMobileDeviceGroupV1FrameworkDataSource struct {
	client *jamfpro.Client
}

// NewSmartMobileDeviceGroupV1FrameworkDataSource creates a new instance of the data source.
func NewSmartMobileDeviceGroupV1FrameworkDataSource() datasource.DataSource {
	return &smartMobileDeviceGroupV1FrameworkDataSource{}
}

// Metadata returns the data source type name.
func (d *smartMobileDeviceGroupV1FrameworkDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_smart_mobile_device_group_v2"
}

// Configure adds the provider configured client to the data source.
func (d *smartMobileDeviceGroupV1FrameworkDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	providerClients, ok := req.ProviderData.(*clients.Clients)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *clients.Clients, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	d.client = providerClients.V1
}

// Schema defines the schema for the data source.
func (d *smartMobileDeviceGroupV1FrameworkDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Data source for retrieving a Jamf Pro Smart Mobile Device Group using the `/api/v1/mobile-device-groups/smart-groups` endpoint.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The unique identifier of the smart mobile device group.",
			},
			"name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The name of the smart mobile device group.",
			},
			"description": schema.StringAttribute{
				Computed:    true,
				Description: "The description of the smart mobile device group.",
			},
			"site_id": commonschema.SiteID(ctx),
		},
		Blocks: map[string]schema.Block{
			"criteria": commonschema.CriteriaDataSource(ctx),
		},
	}
}
