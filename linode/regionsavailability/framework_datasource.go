package regionsavailability

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/linode/linodego/v3"
	"github.com/linode/terraform-provider-linode/v4/linode/helper"
)

type DataSource struct {
	helper.BaseDataSource
}

func NewDataSource() datasource.DataSource {
	return &DataSource{
		BaseDataSource: helper.NewBaseDataSource(
			helper.BaseDataSourceConfig{
				Name:   "linode_regions_availability",
				Schema: &frameworkDataSourceSchema,
			},
		),
	}
}

func (d *DataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	tflog.Debug(ctx, "Read data."+d.Config.Name)

	var data RegionsAvailabilityFilterModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, diagnostic := filterConfig.GenerateID(data.Filters)
	if diagnostic != nil {
		resp.Diagnostics.Append(diagnostic)
		return
	}
	data.ID = id

	result, diagnostic := filterConfig.GetAndFilter(
		ctx,
		d.Meta.Client,
		data.Filters,
		listRegionsAvailability,
		types.StringNull(),
		types.StringNull(),
	)
	if diagnostic != nil {
		resp.Diagnostics.Append(diagnostic)
		return
	}

	data.ParseRegionsAvailability(
		helper.AnySliceToTyped[linodego.RegionAvailability](result),
	)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func listRegionsAvailability(
	ctx context.Context,
	client *linodego.Client,
	filter string,
) ([]any, error) {
	tflog.Trace(ctx, "client.ListRegionsAvailability(...)", map[string]any{
		"filter": filter,
	})

	availabilities, err := client.ListRegionsAvailability(
		ctx,
		&linodego.ListOptions{Filter: filter},
	)
	if err != nil {
		return nil, err
	}

	return helper.TypedSliceToAny(availabilities), nil
}
