package instancetypes

import (
	"context"
	"fmt"

	"github.com/hashicorp/go-set/v3"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/linode/linodego/v3"
	"github.com/linode/terraform-provider-linode/v4/linode/helper"
)

func NewDataSource() datasource.DataSource {
	return &DataSource{
		BaseDataSource: helper.NewBaseDataSource(
			helper.BaseDataSourceConfig{
				Name:   "linode_instance_types",
				Schema: &frameworkDataSourceSchema,
			},
		),
	}
}

type DataSource struct {
	helper.BaseDataSource
}

func (r *DataSource) Read(
	ctx context.Context,
	req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	tflog.Debug(ctx, "Read data."+r.Config.Name)

	var data InstanceTypeFilterModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, d := filterConfig.GenerateID(data.Filters)
	if d != nil {
		resp.Diagnostics.Append(d)
		return
	}
	data.ID = id
	if !data.Region.IsNull() {
		data.ID = types.StringValue(id.ValueString() + ":" + data.Region.ValueString())
	}

	result, d := filterConfig.GetAndFilter(
		ctx, r.Meta.Client, data.Filters, listInstanceTypesInRegion(data.Region.ValueString()), data.Order, data.OrderBy)
	if d != nil {
		resp.Diagnostics.Append(d)
		return
	}

	resp.Diagnostics.Append(data.parseInstanceTypes(ctx, helper.AnySliceToTyped[linodego.LinodeType](result))...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func listInstanceTypesInRegion(region string) func(context.Context, *linodego.Client, string) ([]any, error) {
	return func(ctx context.Context, client *linodego.Client, filter string) ([]any, error) {
		tflog.Debug(ctx, "Listing instance types", map[string]any{
			"filter_header": filter,
		})
		instanceTypes, err := client.ListTypes(ctx, &linodego.ListOptions{Filter: filter})
		if err != nil {
			return nil, err
		}
		if region == "" {
			return helper.TypedSliceToAny(instanceTypes), nil
		}

		availability, err := client.GetRegionAvailability(ctx, region)
		if err != nil {
			return nil, fmt.Errorf("failed to get instance type availability for region %q: %w", region, err)
		}

		available := set.New[string](len(availability))
		for _, entry := range availability {
			if entry.Available {
				available.Insert(entry.Plan)
			}
		}

		filtered := make([]linodego.LinodeType, 0, len(instanceTypes))
		for _, item := range instanceTypes {
			if available.Contains(item.ID) {
				filtered = append(filtered, item)
			}
		}
		return helper.TypedSliceToAny(filtered), nil
	}
}
