package regionsavailability

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/linode/linodego/v3"
	"github.com/linode/terraform-provider-linode/v4/linode/helper/frameworkfilter"
	"github.com/linode/terraform-provider-linode/v4/linode/regionavailability"
)

type RegionsAvailabilityFilterModel struct {
	ID             types.String                                 `tfsdk:"id"`
	Filters        frameworkfilter.FiltersModelType             `tfsdk:"filter"`
	Order          types.String                                 `tfsdk:"order"`
	OrderBy        types.String                                 `tfsdk:"order_by"`
	Availabilities []regionavailability.RegionAvailabilityModel `tfsdk:"availabilities"`
}

func (model *RegionsAvailabilityFilterModel) ParseRegionsAvailability(
	availabilities []linodego.RegionAvailability,
) {
	result := make([]regionavailability.RegionAvailabilityModel, len(availabilities))

	for i := range availabilities {
		result[i].ParseRegionAvailability(&availabilities[i])
	}

	model.Availabilities = result
}
