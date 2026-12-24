package regionavailability

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/linode/linodego/v3"
)

type RegionAvailabilityModel struct {
	Region    types.String `tfsdk:"region"`
	Plan      types.String `tfsdk:"plan"`
	Available types.Bool   `tfsdk:"available"`
}

type DataSourceModel struct {
	ID             types.String              `tfsdk:"id"`
	Availabilities []RegionAvailabilityModel `tfsdk:"availabilities"`
}

func (model *RegionAvailabilityModel) ParseRegionAvailability(
	availability *linodego.RegionAvailability,
) {
	model.Region = types.StringValue(availability.Region)
	model.Plan = types.StringValue(availability.Plan)
	model.Available = types.BoolValue(availability.Available)
}

func (model *DataSourceModel) ParseRegionAvailabilities(
	availabilities []linodego.RegionAvailability,
) {
	result := make([]RegionAvailabilityModel, len(availabilities))

	for i := range availabilities {
		result[i].ParseRegionAvailability(&availabilities[i])
	}

	model.Availabilities = result
}
