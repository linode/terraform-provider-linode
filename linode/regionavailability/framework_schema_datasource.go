package regionavailability

import "github.com/hashicorp/terraform-plugin-framework/datasource/schema"

var FrameworkDataSourceSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"region": schema.StringAttribute{
			Description: "The Region ID.",
			Computed:    true,
		},
		"plan": schema.StringAttribute{
			Description: "The compute instance plan ID.",
			Computed:    true,
		},
		"available": schema.BoolAttribute{
			Description: "Whether the compute instance plan is available in the region.",
			Computed:    true,
		},
	},
}
