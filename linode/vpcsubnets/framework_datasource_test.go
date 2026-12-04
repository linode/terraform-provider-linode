//go:build integration || vpcsubnets

package vpcsubnets_test

import (
	"context"
	"fmt"
	"log"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/linode/linodego/v3"
	"github.com/linode/terraform-provider-linode/v4/linode/acceptance"
	"github.com/linode/terraform-provider-linode/v4/linode/vpcsubnets/tmpl"
)

func TestSmokeTests_vpcsubnets(t *testing.T) {
	tests := []struct {
		name string
		test func(*testing.T)
	}{
		{"TestAccDataSourceVPCSubnets_basic_smoke", TestAccDataSourceVPCSubnets_basic_smoke},
	}

	for _, tt := range tests {
		t.Run(tt.name, tt.test)
	}
}

func TestAccDataSourceVPCSubnets_basic_smoke(t *testing.T) {
	t.Parallel()

	resourceName := "data.linode_vpc_subnets.foobar"
	vpcLabel := acctest.RandomWithPrefix("tf-test")
	client, err := acceptance.GetTestClient()
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	testRegion, err := acceptance.NewRegionSelector(ctx, client).
		WithCapabilities(linodego.CapabilityLinodes, linodego.CapabilityVPCs).
		AvailableForAccount(ctx, linodego.CapabilityLinodes).
		WithSiteType("core").
		Random()
	if err != nil {
		log.Fatal(fmt.Errorf("Error getting region: %s", err))
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tmpl.DataBasic(t, vpcLabel, testRegion, "10.0.0.0/24"),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckResourceAttrGreaterThan(resourceName, "vpc_subnets.#", 0),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("vpc_subnets").AtSliceIndex(0).AtMapKey("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("vpc_subnets").AtSliceIndex(0).AtMapKey("label"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("vpc_subnets").AtSliceIndex(0).AtMapKey("ipv4"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("vpc_subnets").AtSliceIndex(0).AtMapKey("created"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("vpc_subnets").AtSliceIndex(0).AtMapKey("updated"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(
						resourceName,
						tfjsonpath.New("vpc_subnets").AtSliceIndex(0).AtMapKey("linodes").AtSliceIndex(0).AtMapKey("id"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resourceName,
						tfjsonpath.New("vpc_subnets").AtSliceIndex(0).AtMapKey("linodes").AtSliceIndex(0).AtMapKey("interfaces").AtSliceIndex(0).AtMapKey("id"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resourceName,
						tfjsonpath.New("vpc_subnets").AtSliceIndex(0).AtMapKey("databases"),
						knownvalue.ListSizeExact(0),
					),
					statecheck.ExpectKnownValue(
						resourceName,
						tfjsonpath.New("vpc_subnets").AtSliceIndex(0).AtMapKey("nodebalancers"),
						knownvalue.ListSizeExact(0),
					),
					statecheck.ExpectKnownValue(
						resourceName,
						tfjsonpath.New("vpc_subnets").
							AtSliceIndex(0).
							AtMapKey("linodes").
							AtSliceIndex(0).
							AtMapKey("interfaces").
							AtSliceIndex(0).
							AtMapKey("active"),
						knownvalue.Bool(false),
					),
					statecheck.ExpectKnownValue(
						resourceName,
						tfjsonpath.New("vpc_subnets").
							AtSliceIndex(0).
							AtMapKey("linodes").
							AtSliceIndex(0).
							AtMapKey("interfaces").
							AtSliceIndex(0).
							AtMapKey("config_id"),
						knownvalue.NotNull(),
					),
				},
			},
		},
	})
}

func TestAccDataSourceVPCSubnets_dualStack(t *testing.T) {
	t.Parallel()

	resourceName := "data.linode_vpc_subnets.foobar"
	vpcLabel := acctest.RandomWithPrefix("tf-test")

	client, err := acceptance.GetTestClient()
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	targetRegion, err := acceptance.NewRegionSelector(ctx, client).
		WithCapabilities(linodego.CapabilityVPCs, linodego.CapabilityVPCDualStack).
		WithSiteType("core").
		Random()
	if err != nil {
		log.Fatal(err)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tmpl.DataDualStack(t, vpcLabel, targetRegion, "10.0.0.0/24"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resourceName,
						tfjsonpath.New("vpc_subnets").AtSliceIndex(0).AtMapKey("id"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resourceName,
						tfjsonpath.New("vpc_subnets").AtSliceIndex(0).AtMapKey("label"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resourceName,
						tfjsonpath.New("vpc_subnets").AtSliceIndex(0).AtMapKey("ipv4"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resourceName,
						tfjsonpath.New("vpc_subnets").AtSliceIndex(0).AtMapKey("created"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resourceName,
						tfjsonpath.New("vpc_subnets").AtSliceIndex(0).AtMapKey("updated"),
						knownvalue.NotNull(),
					),

					// ipv6 nested block assertions
					statecheck.ExpectKnownValue(
						resourceName,
						tfjsonpath.New("vpc_subnets").AtSliceIndex(0).AtMapKey("ipv6"),
						knownvalue.ListSizeExact(1),
					),
					statecheck.ExpectKnownValue(
						resourceName,
						tfjsonpath.New("vpc_subnets").AtSliceIndex(0).AtMapKey("ipv6").AtSliceIndex(0).AtMapKey("range"),
						knownvalue.NotNull(),
					),
				},
			},
		},
	})
}

func TestAccDataSourceVPCSubnets_natgateway(t *testing.T) {
	t.Parallel()

	resourceName := "data.linode_vpc_subnets.foobar"
	vpcLabel := acctest.RandomWithPrefix("tf-test")
	regionClient, err := acceptance.GetTestClient()
	if err != nil {
		t.Fatal(err)
	}

	testRegion, err := acceptance.NewRegionSelector(context.Background(), regionClient).
		WithCapabilities(linodego.CapabilityVPCs, linodego.CapabilityNATGateway).
		WithSiteType("core").
		Random()
	if err != nil {
		log.Fatal(fmt.Errorf("Error getting region: %s", err))
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tmpl.DataNATGateway(t, vpcLabel, testRegion, "10.0.0.0/24"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resourceName,
						tfjsonpath.New("vpc_subnets").AtSliceIndex(0).AtMapKey("natgateway").AtMapKey("id"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resourceName,
						tfjsonpath.New("vpc_subnets").AtSliceIndex(0).AtMapKey("natgateway").AtMapKey("label"),
						knownvalue.StringExact(vpcLabel+"-first"),
					),
				},
			},
		},
	})
}

func TestAccDataSourceVPCSubnets_filterByLabel(t *testing.T) {
	t.Parallel()

	resourceName := "data.linode_vpc_subnets.foobar"
	vpcLabel := acctest.RandomWithPrefix("tf-test")
	client, err := acceptance.GetTestClient()
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	testRegion, err := acceptance.NewRegionSelector(ctx, client).
		WithCapabilities(linodego.CapabilityVPCs).
		WithSiteType("core").
		Random()
	if err != nil {
		log.Fatal(fmt.Errorf("Error getting region: %s", err))
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tmpl.DataFilterLabel(t, vpcLabel, testRegion, "10.0.0.0/24"),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckResourceAttrGreaterThan(resourceName, "vpc_subnets.#", 0),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resourceName,
						tfjsonpath.New("vpc_subnets").AtSliceIndex(0).AtMapKey("label"),
						knownvalue.StringRegexp(regexp.MustCompile("tf-test")),
					),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("vpc_subnets").AtSliceIndex(0).AtMapKey("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("vpc_subnets").AtSliceIndex(0).AtMapKey("ipv4"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("vpc_subnets").AtSliceIndex(0).AtMapKey("created"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("vpc_subnets").AtSliceIndex(0).AtMapKey("updated"), knownvalue.NotNull()),
				},
			},
		},
	})
}
