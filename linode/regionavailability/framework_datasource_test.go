//go:build integration || regionavailability

package regionavailability_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/linode/terraform-provider-linode/v4/linode/acceptance"
	"github.com/linode/terraform-provider-linode/v4/linode/regionavailability/tmpl"
)

func TestAccDataSourceRegionAvailability_basic(t *testing.T) {
	t.Parallel()

	resourceName := "data.linode_region_availability.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tmpl.DataBasic(t, "us-east"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resourceName,
						tfjsonpath.New("id"),
						knownvalue.StringExact("us-east"),
					),
					statecheck.ExpectKnownValue(
						resourceName,
						tfjsonpath.New("availabilities"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resourceName,
						tfjsonpath.New("availabilities").AtSliceIndex(0).AtMapKey("region"),
						knownvalue.StringExact("us-east"),
					),
				},
			},
		},
	})
}
