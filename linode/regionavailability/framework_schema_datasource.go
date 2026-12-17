package regionavailability

import "github.com/hashicorp/terraform-plugin-framework/datasource/schema"

var RegionAvailabilityEntryAttributes = map[string]schema.Attribute{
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
}

var FrameworkDataSourceSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Description: "The ID of the Region.",
			Required:    true,
		},
		"availabilities": schema.ListNestedAttribute{
			Description: "The compute instance plan availability entries for this region.",
			Computed:    true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: RegionAvailabilityEntryAttributes,
			},
		},
	},
}
