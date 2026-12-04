//go:build integration || vpcsubnet

package vpcsubnet_test

import (
	"context"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/linode/linodego/v3"
	"github.com/linode/terraform-provider-linode/v4/linode/acceptance"
	"github.com/linode/terraform-provider-linode/v4/linode/helper"
	"github.com/linode/terraform-provider-linode/v4/linode/vpcsubnet/tmpl"
)

var testRegion string

func init() {
	client, err := acceptance.GetTestClient()
	if err != nil {
		log.Fatal(fmt.Errorf("Error getting client: %s", err))
	}
	ctx := context.Background()
	r, err := acceptance.NewRegionSelector(ctx, client).
		WithCapabilities(linodego.CapabilityLinodes, linodego.CapabilityVPCs).
		AvailableForAccount(ctx, linodego.CapabilityLinodes).
		WithSiteType("core").
		Random()
	if err != nil {
		log.Fatal(fmt.Errorf("Error getting region: %s", err))
	}

	testRegion = r
}

func TestAccResourceVPCSubnet_basic(t *testing.T) {
	t.Parallel()

	resName := "linode_vpc_subnet.foobar"
	subnetLabel := acctest.RandomWithPrefix("tf-test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             checkVPCSubnetDestroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.Basic(t, subnetLabel, "10.0.0.0/24", testRegion),
				Check: resource.ComposeTestCheckFunc(
					checkVPCSubnetExists,
					resource.TestCheckResourceAttr(resName, "label", subnetLabel),
					resource.TestCheckResourceAttrSet(resName, "id"),
					resource.TestCheckResourceAttrSet(resName, "created"),
					resource.TestCheckResourceAttr(resName, "databases.#", "0"),
				),
			},
			{
				ResourceName:      resName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: resourceImportStateID,
			},
		},
	})
}

func TestAccResourceVPCSubnet_nodebalancer(t *testing.T) {
	t.Parallel()

	resName := "linode_vpc_subnet.foobar"
	subnetLabel := acctest.RandomWithPrefix("tf-test")
	fmt.Printf("Using region %s for VPC subnet tests\n", testRegion)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             checkVPCSubnetDestroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.BasicWithNodebalancer(t, subnetLabel, "10.0.0.0/24", testRegion),
				Check: resource.ComposeTestCheckFunc(
					checkVPCSubnetExists,
					resource.TestCheckResourceAttr(resName, "label", subnetLabel),
					resource.TestCheckResourceAttrSet(resName, "id"),
					resource.TestCheckResourceAttrSet(resName, "created"),
					resource.TestCheckResourceAttr(resName, "databases.#", "0"),
				),
			},
			// Update and wait until the API reflects the NB attachment before asserting
			{
				Config: tmpl.UpdatesWithNodebalancer(t, subnetLabel, "10.0.0.0/24", testRegion),
				Check: resource.ComposeTestCheckFunc(
					checkVPCSubnetExists,
					waitForVPCSubnetNodebalancer(resName, 1, 60*time.Second),
				),
			},
			// Re-apply the same config to force a refresh, then assert on fresh state
			{
				Config: tmpl.UpdatesWithNodebalancer(t, subnetLabel, "10.0.0.0/24", testRegion),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "label", fmt.Sprintf("%s-renamed", subnetLabel)),
					resource.TestCheckResourceAttrSet(resName, "id"),
					resource.TestCheckResourceAttrSet(resName, "updated"),
					resource.TestCheckResourceAttr(resName, "nodebalancers.#", "1"),
					resource.TestCheckResourceAttr(resName, "nodebalancers.0.ipv4_range", "10.0.0.4/30"),
					resource.TestCheckResourceAttrSet(resName, "nodebalancers.0.id"),
				),
			},
			{
				ResourceName:      resName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: resourceImportStateID,
				// TODO:: remove when API response for updated timestamp is consistent
				ImportStateVerifyIgnore: []string{"updated"},
			},
		},
	})
}

func TestAccResourceVPCSubnet_update(t *testing.T) {
	t.Parallel()
	resName := "linode_vpc_subnet.foobar"
	subnetLabel := acctest.RandomWithPrefix("tf-test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             checkVPCSubnetDestroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.Basic(t, subnetLabel, "192.168.0.0/26", testRegion),
				Check: resource.ComposeTestCheckFunc(
					checkVPCSubnetExists,
					resource.TestCheckResourceAttr(resName, "label", subnetLabel),
					resource.TestCheckResourceAttrSet(resName, "id"),
					resource.TestCheckResourceAttrSet(resName, "created"),
				),
			},
			{
				Config: tmpl.Updates(t, subnetLabel, "192.168.0.0/26", testRegion),
				Check: resource.ComposeTestCheckFunc(
					checkVPCSubnetExists,
					resource.TestCheckResourceAttr(resName, "label", fmt.Sprintf("%s-renamed", subnetLabel)),
					resource.TestCheckResourceAttrSet(resName, "id"),
					resource.TestCheckResourceAttrSet(resName, "updated"),
				),
			},
			{
				ResourceName:      resName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: resourceImportStateID,
				// TODO:: remove when API response for updated timestamp is consistent
				ImportStateVerifyIgnore: []string{"updated"},
			},
		},
	})
}

func TestAccResourceVPCSubnet_dualStack(t *testing.T) {
	t.Parallel()

	resName := "linode_vpc_subnet.foobar"
	subnetLabel := acctest.RandomWithPrefix("tf-test")

	client, err := acceptance.GetTestClient()
	if err != nil {
		t.Fatal(err)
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
		CheckDestroy:             checkVPCSubnetDestroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.DualStack(t, subnetLabel, "10.0.0.0/24", targetRegion),
				Check:  checkVPCSubnetExists,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("label"),
						knownvalue.StringExact(subnetLabel),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("id"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("created"),
						knownvalue.NotNull(),
					),

					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("ipv6"),
						knownvalue.ListSizeExact(1),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("ipv6").AtSliceIndex(0).AtMapKey("range"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("ipv6").AtSliceIndex(0).AtMapKey("allocated_range"),
						knownvalue.NotNull(),
					),
				},
			},
			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateIdFunc:       resourceImportStateID,
				ImportStateVerifyIgnore: []string{"ipv6.0.range"},
			},
		},
	})
}

func TestAccResourceVPCSubnet_create_InvalidLabel_basic(t *testing.T) {
	t.Parallel()

	subnetLabel := acctest.RandomWithPrefix("tf-test") + "!?#"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             checkVPCSubnetDestroy,
		Steps: []resource.TestStep{
			{
				Config:      tmpl.Basic(t, subnetLabel, "172.16.0.0/24", testRegion),
				ExpectError: regexp.MustCompile("Must only use ASCII letters, numbers, underscores, dashes and\\s+periods"),
			},
		},
	})
}

func TestAccResourceVPCSubnet_update_invalidLabel(t *testing.T) {
	t.Parallel()
	resName := "linode_vpc_subnet.foobar"
	subnetLabel := acctest.RandomWithPrefix("tf-test")

	invalidLabel := "invalid_test_label_!?#"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             checkVPCSubnetDestroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.Basic(t, subnetLabel, "192.168.0.0/26", testRegion),
				Check: resource.ComposeTestCheckFunc(
					checkVPCSubnetExists,
					resource.TestCheckResourceAttr(resName, "label", subnetLabel),
					resource.TestCheckResourceAttrSet(resName, "id"),
					resource.TestCheckResourceAttrSet(resName, "created"),
				),
			},
			{
				Config:      tmpl.Updates(t, invalidLabel, "192.168.0.0/26", testRegion),
				ExpectError: regexp.MustCompile("Must only use ASCII letters, numbers, underscores, dashes and\\s+periods"),
			},
		},
	})
}

func TestAccResourceVPCSubnet_attached(t *testing.T) {
	t.Parallel()

	resName := "linode_vpc_subnet.foobar"
	subnetLabel := acctest.RandomWithPrefix("tf-test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             checkVPCSubnetDestroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.Attached(t, subnetLabel, "10.0.0.0/24", testRegion),
				Check: resource.ComposeTestCheckFunc(
					checkVPCSubnetExists,
					resource.TestCheckResourceAttr(resName, "label", subnetLabel),
					resource.TestCheckResourceAttrSet(resName, "id"),
					resource.TestCheckResourceAttrSet(resName, "created"),
				),
			},
			{
				// Refresh the configuration so the `linodes` field is updated
				Config: tmpl.Attached(t, subnetLabel, "10.0.0.0/24", testRegion),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "linodes.#", "1"),
					resource.TestCheckResourceAttrSet(resName, "linodes.0.id"),
					resource.TestCheckResourceAttr(resName, "linodes.0.interfaces.#", "1"),
					resource.TestCheckResourceAttrSet(resName, "linodes.0.interfaces.0.id"),
					resource.TestCheckResourceAttr(resName, "linodes.0.interfaces.0.active", "false"),
				),
			},
			{
				ResourceName:      resName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: resourceImportStateID,
			},
		},
	})
}

func TestAccResourceVPCSubnet_vpcType(t *testing.T) {
	t.Parallel()

	resName := "linode_vpc_subnet.foobar"
	subnetLabel := acctest.RandomWithPrefix("tf-test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             checkVPCSubnetDestroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.VPCType(t, subnetLabel, "10.0.0.0/24", testRegion, "regular"),
				Check:  checkVPCSubnetExists,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("label"),
						knownvalue.StringExact(subnetLabel),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("vpc_type"),
						knownvalue.StringExact("regular"),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("id"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("ipv4"),
						knownvalue.StringExact("10.0.0.0/24"),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("created"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("databases"),
						knownvalue.ListSizeExact(0),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("nodebalancers"),
						knownvalue.ListSizeExact(0),
					),
				},
			},
			{
				ResourceName:      resName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: resourceImportStateID,
			},
		},
	})
}

func TestAccResourceVPCSubnet_vpcTypeRDMA(t *testing.T) {
	t.Parallel()

	resName := "linode_vpc_subnet.foobar"
	subnetLabel := acctest.RandomWithPrefix("tf-test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             checkVPCSubnetDestroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.VPCType(t, subnetLabel, "10.0.0.0/24", testRegion, "rdma"),
				Check:  checkVPCSubnetExists,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("label"),
						knownvalue.StringExact(subnetLabel),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("vpc_type"),
						knownvalue.StringExact("rdma"),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("id"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("ipv4"),
						knownvalue.StringExact("10.0.0.0/24"),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("databases"),
						knownvalue.ListSizeExact(0),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("nodebalancers"),
						knownvalue.ListSizeExact(0),
					),
				},
			},
			{
				ResourceName:      resName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: resourceImportStateID,
			},
		},
	})
}

func TestAccResourceVPCSubnet_natgatewayAddThenRemoveOmitted(t *testing.T) {
	t.Parallel()

	resName := "linode_vpc_subnet.foobar"
	subnetLabel := acctest.RandomWithPrefix("tf-test")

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
		CheckDestroy:             checkVPCSubnetDestroy,
		Steps: []resource.TestStep{
			{
				// No natgateway_id
				Config: tmpl.NATGateway(t, subnetLabel, "10.0.0.0/24", testRegion, ""),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("natgateway_id"),
						knownvalue.Null(),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("natgateway_details"),
						knownvalue.Null(),
					),
				},
			},
			{
				// Assign a NAT Gateway with natgateway_id
				Config: tmpl.NATGateway(t, subnetLabel, "10.0.0.0/24", testRegion, "first"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("natgateway_id"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("natgateway_details").AtMapKey("label"),
						knownvalue.StringExact(subnetLabel+"-first"),
					),
				},
			},
			{
				// Unassign the NAT Gateway by omitting natgateway_id
				Config: tmpl.NATGateway(t, subnetLabel, "10.0.0.0/24", testRegion, ""),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("natgateway_id"),
						knownvalue.Null(),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("natgateway_details"),
						knownvalue.Null(),
					),
				},
			},
			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateIdFunc:       resourceImportStateID,
				ImportStateVerifyIgnore: []string{"updated"},
			},
		},
	})
}

func TestAccResourceVPCSubnet_natgatewayReplaceThenRemoveNull(t *testing.T) {
	t.Parallel()

	resName := "linode_vpc_subnet.foobar"
	subnetLabel := acctest.RandomWithPrefix("tf-test")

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
		CheckDestroy:             checkVPCSubnetDestroy,
		Steps: []resource.TestStep{
			{
				// Assign the first NAT Gateway
				Config: tmpl.NATGateway(t, subnetLabel, "10.0.0.0/24", testRegion, "first"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("natgateway_id"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("natgateway_details").AtMapKey("label"),
						knownvalue.StringExact(subnetLabel+"-first"),
					),
				},
			},
			{
				// Replace with the second NAT Gateway
				Config: tmpl.NATGateway(t, subnetLabel, "10.0.0.0/24", testRegion, "second"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("natgateway_id"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("natgateway_details").AtMapKey("label"),
						knownvalue.StringExact(subnetLabel+"-second"),
					),
				},
			},
			{
				// Unassign the NAT Gateway with natgateway_id = null
				Config: tmpl.NATGateway(t, subnetLabel, "10.0.0.0/24", testRegion, "null"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("natgateway_id"),
						knownvalue.Null(),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("natgateway_details"),
						knownvalue.Null(),
					),
				},
			},
			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateIdFunc:       resourceImportStateID,
				ImportStateVerifyIgnore: []string{"updated"},
			},
		},
	})
}

func checkVPCSubnetExists(s *terraform.State) error {
	client := acceptance.TestAccSDKv2Provider.Meta().(*helper.ProviderMeta).Client

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "linode_vpc_subnet" {
			continue
		}

		id, err := strconv.Atoi(rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("Error parsing %v to int", rs.Primary.ID)
		}

		vpcID, err := strconv.Atoi(rs.Primary.Attributes["vpc_id"])
		if err != nil {
			return fmt.Errorf("failed to parse vpc_id: %w", err)
		}

		_, err = client.GetVPCSubnet(context.Background(), vpcID, id)
		if err != nil {
			return fmt.Errorf("Error retrieving state of VPC subnet %s: %s", rs.Primary.Attributes["label"], err)
		}
	}

	return nil
}

func checkVPCSubnetDestroy(s *terraform.State) error {
	client := acceptance.TestAccSDKv2Provider.Meta().(*helper.ProviderMeta).Client
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "linode_vpc_subnet" {
			continue
		}

		id, err := strconv.Atoi(rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("Error parsing %v to int", rs.Primary.ID)
		}
		if id == 0 {
			return fmt.Errorf("Would have considered %v as %d", rs.Primary.ID, id)
		}

		vpcID, err := strconv.Atoi(rs.Primary.Attributes["vpc_id"])
		if err != nil {
			return fmt.Errorf("failed to parse vpc_id: %w", err)
		}

		_, err = client.GetVPCSubnet(context.Background(), vpcID, id)

		if err == nil {
			return fmt.Errorf("Linode VPC subnet with id %d still exists", id)
		}

		if apiErr, ok := err.(*linodego.Error); ok && apiErr.Code != 404 {
			return fmt.Errorf("Error requesting Linode VPC subnet with id %d", id)
		}
	}

	return nil
}

func resourceImportStateID(s *terraform.State) (string, error) {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "linode_vpc_subnet" {
			continue
		}

		id, err := strconv.Atoi(rs.Primary.ID)
		if err != nil {
			return "", fmt.Errorf("Error parsing ID %v to int", rs.Primary.ID)
		}
		vpcID, err := strconv.Atoi(rs.Primary.Attributes["vpc_id"])
		if err != nil {
			return "", fmt.Errorf("Error parsing vpc_id %v to int", rs.Primary.Attributes["vpc_id"])
		}
		return fmt.Sprintf("%d,%d", vpcID, id), nil
	}

	return "", fmt.Errorf("Error finding linode_vpc_subnet")
}
