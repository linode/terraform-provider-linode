//go:build unit

package regionsavailability

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/linode/linodego/v3"
	"github.com/stretchr/testify/assert"
)

func TestParseRegionsAvailability(t *testing.T) {
	availabilities := []linodego.RegionAvailability{
		{
			Region:    "us-east",
			Plan:      "g6-standard-1",
			Available: true,
		},
		{
			Region:    "us-mia",
			Plan:      "g1-gpu-rtx6000-1",
			Available: false,
		},
	}

	model := &RegionsAvailabilityFilterModel{}
	model.ParseRegionsAvailability(availabilities)

	assert.Len(t, model.Availabilities, len(availabilities))
	for i, expected := range availabilities {
		assert.Equal(t, types.StringValue(expected.Region), model.Availabilities[i].Region)
		assert.Equal(t, types.StringValue(expected.Plan), model.Availabilities[i].Plan)
		assert.Equal(t, types.BoolValue(expected.Available), model.Availabilities[i].Available)
	}
}
