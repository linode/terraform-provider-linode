package regionsavailability

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/linode/terraform-provider-linode/v4/linode/helper/frameworkfilter"
	"github.com/linode/terraform-provider-linode/v4/linode/regionavailability"
)

var filterConfig = frameworkfilter.Config{
	"region": {APIFilterable: true, TypeFunc: frameworkfilter.FilterTypeString},
	"plan":   {APIFilterable: true, TypeFunc: frameworkfilter.FilterTypeString},
	// TODO: Re-enable API filtering after the API issue affecting the available field is resolved.
	"available": {APIFilterable: false, TypeFunc: frameworkfilter.FilterTypeBool},
}

var frameworkDataSourceSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Description: "The data source's unique ID.",
			Computed:    true,
		},
		"availabilities": schema.ListNestedAttribute{
			Description: "The compute instance plan availability entries.",
			Computed:    true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: regionavailability.RegionAvailabilityEntryAttributes,
			},
		},
		"filter": filterConfig.NestedAttributeSchema(),
	},
}
