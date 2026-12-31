package smart_computer_group_v3

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func (d *smartComputerGroupV3DataSource) Read(
	ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse,
) {
	var data smartComputerGroupV3DataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if d.client == nil {
		resp.Diagnostics.AddError("Unconfigured Smart Computer Group V3", "The provider has not supplied a Jamf Pro SDK client.")
		return
	}
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()
	id := data.ID.ValueString()
	if id == "" {
		list, _, err := d.client.ListSmartV3(ctx, nil)
		if err != nil {
			resp.Diagnostics.AddError("Error Finding Smart Computer Group V3", err.Error())
			return
		}
		if list == nil {
			resp.Diagnostics.AddError("Error Finding Smart Computer Group V3", errMissingResponse.Error())
			return
		}
		name := data.Name.ValueString()
		for _, item := range list.Results {
			if !strings.EqualFold(item.Name, name) {
				continue
			}
			if id != "" {
				resp.Diagnostics.AddError("Error Finding Smart Computer Group V3",
					fmt.Sprintf("multiple smart computer groups have the requested name: %q", name))
				return
			}
			id = item.ID
		}
		if id == "" {
			resp.Diagnostics.AddError("Error Finding Smart Computer Group V3",
				fmt.Sprintf("smart computer group with name %q not found", name))
			return
		}
	}
	group, _, err := d.client.GetSmartByIDV3(ctx, id)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Smart Computer Group V3", err.Error())
		return
	}
	if group == nil {
		resp.Diagnostics.AddError("Error Reading Smart Computer Group V3", errMissingResponse.Error())
		return
	}
	model := smartComputerGroupV3ResourceModel{ID: types.StringValue(id)}
	resp.Diagnostics.Append(state(ctx, &model, group)...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.ID, data.Name, data.Description = model.ID, model.Name, model.Description
	data.SiteID, data.Criteria = model.SiteID, model.Criteria
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
