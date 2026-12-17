package regionavailability

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/linode/terraform-provider-linode/v4/linode/helper"
)

func NewDataSource() datasource.DataSource {
	return &DataSource{
		BaseDataSource: helper.NewBaseDataSource(
			helper.BaseDataSourceConfig{
				Name:   "linode_region_availability",
				Schema: &FrameworkDataSourceSchema,
			},
		),
	}
}

type DataSource struct {
	helper.BaseDataSource
}

func (d *DataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	tflog.Debug(ctx, "Read data."+d.Config.Name)

	var data DataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	regionID := data.ID.ValueString()
	availabilities, err := d.Meta.Client.GetRegionAvailability(ctx, regionID)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to find the Linode Region Availability",
			fmt.Sprintf(
				"Error finding the specified Linode Region Availability %s: %s",
				regionID,
				err,
			),
		)
		return
	}

	data.ParseRegionAvailabilities(availabilities)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
