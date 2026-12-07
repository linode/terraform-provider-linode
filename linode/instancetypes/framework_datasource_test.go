//go:build integration || instancetypes

package instancetypes_test

import (
	"cmp"
	"context"
	"os"
	"testing"

	"github.com/hashicorp/go-set/v3"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/linode/terraform-provider-linode/v4/linode/acceptance"
	"github.com/linode/terraform-provider-linode/v4/linode/instancetypes/tmpl"
	"github.com/stretchr/testify/require"
)

func TestAccDataSourceInstanceTypes_region(t *testing.T) {
	t.Parallel()

	const region = "us-east"
	const resourceName = "data.linode_instance_types.foobar"
	client, err := acceptance.GetTestClient()
	require.NoError(t, err)
	apiVersion := cmp.Or(os.Getenv("LINODE_API_VERSION"), "v4")
	client.SetAPIVersion(apiVersion)

	ctx := context.Background()
	availability, err := client.GetRegionAvailability(ctx, region)
	require.NoError(t, err)
	instanceTypes, err := client.ListTypes(ctx, nil)
	require.NoError(t, err)

	available := set.New[string](len(availability))
	for _, entry := range availability {
		if entry.Available {
			available.Insert(entry.Plan)
		}
	}
	require.NotEmpty(t, instanceTypes, "the API returned no instance types")
	expected := make([]knownvalue.Check, 0, len(instanceTypes))
	for _, instanceType := range instanceTypes {
		if available.Contains(instanceType.ID) {
			expected = append(expected, knownvalue.StringExact(instanceType.ID))
		}
	}
	if len(expected) == len(instanceTypes) {
		t.Skipf("all instance types are available in %s; cannot exercise regional filtering", region)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tmpl.DataRegion(t, region, apiVersion),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("region"), knownvalue.StringExact(region)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("types"), knownvalue.ListSizeExact(len(expected))),
					statecheck.ExpectKnownOutputValue("available_type_ids", knownvalue.SetExact(expected)),
					statecheck.ExpectKnownValue("data.linode_instance_types.empty", tfjsonpath.New("types"),
						knownvalue.ListSizeExact(0)),
				},
			},
		},
	})
}
