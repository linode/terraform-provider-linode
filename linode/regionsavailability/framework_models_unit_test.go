//go:build unit

package regionsavailability

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/linode/linodego/v3"
	"github.com/linode/terraform-provider-linode/v4/linode/helper"
	"github.com/linode/terraform-provider-linode/v4/linode/helper/frameworkfilter"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func TestAvailableFilterIsAppliedLocally(t *testing.T) {
	availabilities := []linodego.RegionAvailability{
		{
			Region:    "us-east",
			Plan:      "g6-standard-1",
			Available: true,
		},
		{
			Region:    "us-east",
			Plan:      "g1-gpu-rtx6000-1",
			Available: false,
		},
	}
	filters := frameworkfilter.FiltersModelType{
		{
			Name: types.StringValue("available"),
			Values: []types.String{
				types.StringValue("true"),
			},
		},
	}

	var apiFilter string
	result, diagnostic := filterConfig.GetAndFilter(
		context.Background(),
		nil,
		filters,
		func(_ context.Context, _ *linodego.Client, filter string) ([]any, error) {
			apiFilter = filter
			return helper.TypedSliceToAny(availabilities), nil
		},
		types.StringNull(),
		types.StringNull(),
	)

	require.Nil(t, diagnostic)
	require.NotContains(t, apiFilter, `"available"`)
	require.Len(t, result, 1)
	assert.Equal(t, availabilities[0], result[0])
}
