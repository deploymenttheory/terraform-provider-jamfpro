package smart_computer_group_v2

import (
	"context"
	"time"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/jamf_pro_api/smart_computer_groups"
	"github.com/deploymenttheory/terraform-provider-jamfpro/internal/clients"
	commonschema "github.com/deploymenttheory/terraform-provider-jamfpro/internal/common/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"resty.dev/v3"
)

const (
	ResourceName  = "jamfpro_smart_computer_group"
	CreateTimeout = 180
	UpdateTimeout = 180
	ReadTimeout   = 180
	DeleteTimeout = 180
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &smartComputerGroupV2FrameworkResource{}
	_ resource.ResourceWithConfigure   = &smartComputerGroupV2FrameworkResource{}
	_ resource.ResourceWithImportState = &smartComputerGroupV2FrameworkResource{}
)

// NewSmartComputerGroupV2FrameworkResource is a helper function to simplify the provider implementation.
func NewSmartComputerGroupV2FrameworkResource() resource.Resource {
	return &smartComputerGroupV2FrameworkResource{pollInterval: 250 * time.Millisecond}
}

// smartComputerGroupV2FrameworkResource defines the resource implementation.
type smartComputerGroupV2FrameworkResource struct {
	client       smartComputerGroupV2API
	pollInterval time.Duration
}

type smartComputerGroupV2API interface {
	GetByID(context.Context, string) (*smart_computer_groups.ResourceSmartGroup, *resty.Response, error)
	Create(context.Context, *smart_computer_groups.RequestSmartGroup) (*smart_computer_groups.CreateResponse, *resty.Response, error)
	UpdateByID(context.Context, string, *smart_computer_groups.RequestSmartGroup) (*smart_computer_groups.ResourceSmartGroup, *resty.Response, error)
	DeleteByID(context.Context, string) (*resty.Response, error)
}

func (r *smartComputerGroupV2FrameworkResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_smart_computer_group_v2"
}

func (r *smartComputerGroupV2FrameworkResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	providerClients, ok := req.ProviderData.(*clients.Clients)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			"Expected *clients.Clients, got: %T. Please report this issue to the provider developers.",
		)
		return
	}
	client := providerClients.V2

	r.client = client.JamfProAPI.SmartComputerGroups
}

func (r *smartComputerGroupV2FrameworkResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *smartComputerGroupV2FrameworkResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Version:             1,
		MarkdownDescription: "Manages a Jamf Pro Smart Computer Group using the `/api/v2/computer-groups/smart-groups` endpoint.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The unique identifier of the smart computer group.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the smart computer group.",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "The description of the smart computer group.",
				Optional:            true,
			},
			"site_id":  commonschema.SiteID(ctx),
			"timeouts": commonschema.Timeouts(ctx),
		},
		Blocks: map[string]schema.Block{
			"criteria": commonschema.CriteriaResource(ctx),
		},
	}
}
