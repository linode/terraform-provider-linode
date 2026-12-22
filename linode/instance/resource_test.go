//go:build integration || instance

package instance_test

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/linode/linodego/v3"
	"github.com/linode/terraform-provider-linode/v4/linode/acceptance"
	"github.com/linode/terraform-provider-linode/v4/linode/helper"
	"github.com/linode/terraform-provider-linode/v4/linode/instance/tmpl"
	"github.com/stretchr/testify/require"
)

var testRegion string

func init() {
	resource.AddTestSweepers("linode_instance", &resource.Sweeper{
		Name: "linode_instance",
		F:    sweep,
	})

	ctx := context.Background()
	client, err := acceptance.GetTestClient()
	if err != nil {
		log.Fatal(err)
	}

	region, err := acceptance.NewRegionSelector(ctx, client).WithCapabilities(
		linodego.CapabilityLinodes, linodego.CapabilityVlans, linodego.CapabilityVPCs, linodego.CapabilityDiskEncryption, linodego.CapabilityBlockStorage,
	).WithSiteType("core").AvailableForAccount(ctx, linodego.CapabilityLinodes, linodego.CapabilityBlockStorage).Random()
	if err != nil {
		log.Fatal(err)
	}

	testRegion = region
}

func sweep(prefix string) error {
	client, err := acceptance.GetTestClient()
	if err != nil {
		return fmt.Errorf("Error getting client: %s", err)
	}

	listOpts := acceptance.SweeperListOptions(prefix, "label")
	instances, err := client.ListInstances(context.Background(), listOpts)
	if err != nil {
		return fmt.Errorf("Error getting instances: %s", err)
	}
	for _, instance := range instances {
		if !acceptance.ShouldSweep(prefix, instance.Label) {
			continue
		}
		err := client.DeleteInstance(context.Background(), instance.ID)
		if err != nil {
			return fmt.Errorf("Error destroying %s during sweep: %s", instance.Label, err)
		}
	}

	return nil
}

func TestSmokeTests_instance(t *testing.T) {
	tests := []struct {
		name string
		test func(*testing.T)
	}{
		{"TestAccResourceInstance_basic_smoke", TestAccResourceInstance_basic_smoke},
	}

	for _, tt := range tests {
		t.Run(tt.name, tt.test)
	}
}

func TestAccResourceInstance_basic_smoke(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.Basic(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "image", acceptance.TestImageLatest),
					resource.TestCheckResourceAttr(resName, "region", testRegion),
					resource.TestCheckResourceAttr(resName, "swap_size", "256"),
					resource.TestCheckResourceAttrSet(resName, "host_uuid"),
					resource.TestMatchResourceAttr(resName, "ipv6", regexp.MustCompile(`/128$`)),
				),
			},

			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"root_pass", "authorized_keys", "image", "resize_disk", "migration_type", "firewall_id", "capabilities"},
			},
		},
	})
}

func TestAccResourceInstance_imageAuthKeysOnly(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.ImageAuthKeysOnly(t, instanceName, acceptance.PublicKeyMaterial, testRegion),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "image", acceptance.TestImageLatest),
					resource.TestCheckResourceAttr(resName, "region", testRegion),
				),
			},
		},
	})
}

func TestAccResourceInstance_imageAuthUsersOnly(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.ImageAuthUsersOnly(t, instanceName, acceptance.PublicKeyMaterial, testRegion),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "image", acceptance.TestImageLatest),
					resource.TestCheckResourceAttr(resName, "region", testRegion),
				),
			},
		},
	})
}

func TestAccResourceInstance_imageNoAuth(t *testing.T) {
	t.Parallel()

	instanceName := acctest.RandomWithPrefix("tf_test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config:      tmpl.ImageNoAuth(t, instanceName, testRegion),
				ExpectError: regexp.MustCompile("at least one of 'authorized_keys', 'authorized_users', or 'root_pass' must be specified"),
			},
		},
	})
}

func TestAccResourceInstance_kernelBootSize(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.KernelBootSize(t, instanceName, rootPass, testRegion, "linode/latest-64bit", 9000),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("label"), knownvalue.StringExact(instanceName)),
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("image"), knownvalue.StringExact(acceptance.TestImageLatest)),
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("region"), knownvalue.StringExact(testRegion)),
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("status"), knownvalue.StringExact("running")),
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("kernel"), knownvalue.StringExact("linode/latest-64bit")),
					statecheck.ExpectKnownValue(resName, tfjsonpath.New("boot_size"), knownvalue.Int64Exact(9000)),
				},
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
				),
			},
		},
	})
}

func TestAccResourceInstance_vpu(t *testing.T) {
	t.Parallel()
	t.Skip("Skipping test: no regions currently available with accelerated instance types.")

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test_vpu")
	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.VPU(t, instanceName, acceptance.PublicKeyMaterial, "in-maa", rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g1-accelerated-netint-vpu-t1u1-s"),
					resource.TestCheckResourceAttr(resName, "image", acceptance.TestImageLatest),
					resource.TestCheckResourceAttr(resName, "region", "in-maa"),
					resource.TestCheckResourceAttr(resName, "swap_size", "256"),
					resource.TestCheckResourceAttrSet(resName, "host_uuid"),
					resource.TestCheckResourceAttrSet(resName, "specs.0.accelerated_devices"),
				),
			},

			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"root_pass", "authorized_keys", "image", "resize_disk", "migration_type", "firewall_id", "capabilities"},
			},
		},
	})
}

func TestAccResourceInstance_watchdogDisabled(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	instanceName := acctest.RandomWithPrefix("tf_test")
	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.WatchdogDisabled(t, instanceName, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "watchdog_enabled", "false"),
				),
			},
			{
				Config:   tmpl.WatchdogDisabled(t, instanceName, testRegion, rootPass),
				PlanOnly: true,
			},
		},
	})
}

func TestAccResourceInstance_authorizedUsers(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	rootPass := acctest.RandString(64)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.AuthorizedUsers(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "image", acceptance.TestImageLatest),
					resource.TestCheckResourceAttr(resName, "region", testRegion),
					resource.TestCheckResourceAttr(resName, "swap_size", "256"),
				),
			},

			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"root_pass", "authorized_users", "image", "resize_disk", "migration_type", "firewall_id", "capabilities"},
			},
		},
	})
}

func TestAccResourceInstance_validateAuthorizedKeys(t *testing.T) {
	t.Parallel()

	instanceName := acctest.RandomWithPrefix("tf_test")
	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.AuthorizedKeysEmpty(t, instanceName, testRegion),
				ExpectError: regexp.MustCompile(
					"invalid input for authorized_keys"),
			},
			{
				Config: tmpl.DiskAuthorizedKeysEmpty(t, instanceName, testRegion, rootPass),
				ExpectError: regexp.MustCompile(
					"invalid input for disk authorized_keys"),
			},
		},
	})
}

func TestAccResourceInstance_interfaces(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	rootPass := acctest.RandString(16) + "!A1a"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.Interfaces(t, instanceName, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "region", testRegion),
					resource.TestCheckResourceAttr(resName, "image", acceptance.TestImageLatest),

					resource.TestCheckResourceAttr(resName, "config.0.interface.#", "1"),

					resource.TestCheckResourceAttr(resName, "config.0.interface.0.purpose", "vlan"),
					resource.TestCheckResourceAttr(resName, "config.0.interface.0.label", "tf-really-cool-vlan"),
				),
			},
			{
				Config: tmpl.InterfacesUpdate(t, instanceName, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "config.0.interface.#", "2"),

					resource.TestCheckResourceAttr(resName, "config.0.interface.0.purpose", "public"),

					resource.TestCheckResourceAttr(resName, "config.0.interface.1.purpose", "vlan"),
					resource.TestCheckResourceAttr(resName, "config.0.interface.1.label", "tf-really-cool-vlan"),
				),
			},
			{
				Config: tmpl.InterfacesUpdateEmpty(t, instanceName, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "config.0.interface.#", "1"),
				),
			},
			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"root_pass", "image", "interface", "resize_disk", "migration_type", "firewall_id"},
			},
		},
	})
}

func TestAccResourceInstance_config(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.WithConfig(t, instanceName, testRegion),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "region", testRegion),
					// resource.TestCheckResourceAttr(resName, "kernel", "linode/latest-64bit"),
					resource.TestCheckResourceAttr(resName, "swap_size", "0"),
					resource.TestCheckResourceAttr(resName, "alerts.0.cpu", "60"),

					resource.TestCheckResourceAttrSet(resName, "config.0.id"),
					resource.TestCheckResourceAttr(resName, "config.0.run_level", "binbash"),
					resource.TestCheckResourceAttr(resName, "config.0.virt_mode", "fullvirt"),
					resource.TestCheckResourceAttr(resName, "config.0.memory_limit", "1024"),

					checkComputeInstanceConfigs(&instance, testConfig("config", testConfigKernel("linode/latest-64bit"))),
				),
			},

			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"resize_disk", "migration_type", "firewall_id"},
			},
		},
	})
}

func TestAccResourceInstance_configPair(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.MultipleConfigs(t, instanceName, testRegion),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "region", testRegion),
					// resource.TestCheckResourceAttr(resName, "kernel", "linode/latest-64bit"),

					resource.TestCheckResourceAttr(resName, "swap_size", "0"),
					checkComputeInstanceConfigs(&instance, testConfig("configa", testConfigKernel("linode/latest-64bit"))),
					checkComputeInstanceConfigs(&instance, testConfig("configb", testConfigKernel("linode/latest-32bit"))),
				),
			},

			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"boot_config_label", "resize_disk", "migration_type", "firewall_id"},
			},
		},
	})
}

func TestAccResourceInstance_configInterfaces(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.ConfigInterfaces(t, instanceName, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "region", testRegion),

					resource.TestCheckResourceAttr(resName, "config.#", "1"),
					resource.TestCheckResourceAttr(resName, "config.0.interface.#", "1"),
					resource.TestCheckResourceAttr(resName, "config.0.interface.0.purpose", "vlan"),
					resource.TestCheckResourceAttr(resName, "config.0.interface.0.label", "tf-really-cool-vlan"),
					resource.TestCheckResourceAttr(resName, "config.0.label", "config"),
					resource.TestCheckResourceAttr(resName, "boot_config_label", "config"),
				),
			},
			{
				Config: tmpl.ConfigInterfacesMultiple(t, instanceName, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "config.#", "2"),
					resource.TestCheckResourceAttr(resName, "config.0.interface.#", "1"),
					resource.TestCheckResourceAttr(resName, "config.0.interface.0.purpose", "vlan"),
					resource.TestCheckResourceAttr(resName, "config.0.interface.0.label", "tf-really-cool-vlan"),
					resource.TestCheckResourceAttr(resName, "config.0.label", "config"),
					resource.TestCheckResourceAttr(resName, "config.1.interface.#", "2"),
					resource.TestCheckResourceAttr(resName, "boot_config_label", "config"),
				),
			},
			{
				PreConfig: testAccAssertReboot(t, true, &instance),
				Config:    tmpl.ConfigInterfacesUpdate(t, instanceName, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "config.#", "2"),
					resource.TestCheckResourceAttr(resName, "config.0.interface.#", "2"),
					resource.TestCheckResourceAttr(resName, "config.0.label", "config"),
					resource.TestCheckResourceAttr(resName, "boot_config_label", "config"),
				),
			},
			{
				PreConfig: testAccAssertReboot(t, true, &instance),
				Config:    tmpl.ConfigInterfacesUpdateEmpty(t, instanceName, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "config.0.interface.#", "0"),
				),
			},
			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"resize_disk", "migration_type", "firewall_id"},
			},
		},
	})
}

func TestAccResourceInstance_configInterfacesNoReboot(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.ConfigInterfaces(t, instanceName, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "region", testRegion),
					resource.TestCheckResourceAttr(resName, "config.#", "1"),
					resource.TestCheckResourceAttr(resName, "config.0.interface.#", "1"),
					resource.TestCheckResourceAttr(resName, "config.0.interface.0.purpose", "vlan"),
					resource.TestCheckResourceAttr(resName, "config.0.interface.0.label", "tf-really-cool-vlan"),
					resource.TestCheckResourceAttr(resName, "config.0.label", "config"),
					resource.TestCheckResourceAttr(resName, "boot_config_label", "config"),
				),
			},
			{
				Config: tmpl.ConfigInterfacesUpdateNoReboot(t, instanceName, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resName, "config.#", "2"),
					resource.TestCheckResourceAttr(resName, "config.0.interface.#", "0"),
					resource.TestCheckResourceAttr(resName, "config.0.label", "config"),
					resource.TestCheckResourceAttr(resName, "boot_config_label", "config"),
				),
			},
			{
				PreConfig: testAccAssertReboot(t, false, &instance),
				Config:    tmpl.ConfigInterfacesUpdateNoReboot(t, instanceName, testRegion, rootPass),
			},
			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"resize_disk", "boot_config_label", "migration_type", "firewall_id"},
			},
		},
	})
}

func testAccAssertReboot(t *testing.T, shouldRestart bool, instance *linodego.Instance) func() {
	return func() {
		client := acceptance.TestAccSDKv2Provider.Meta().(*helper.ProviderMeta).Client
		eventFilter := fmt.Sprintf(`{"entity.type": "linode", "entity.id": %d, "action": "linode_reboot", "created": { "+gte": "%s" }}`,
			instance.ID, instance.Created.Format("2006-01-02T15:04:05"))

		events, err := client.ListEvents(context.Background(), &linodego.ListOptions{Filter: eventFilter})
		if err != nil {
			t.Fail()
		}

		if len(events) == 0 && shouldRestart {
			t.Fatal("expected instance to have been rebooted")
		}

		if len(events) > 0 && !shouldRestart {
			t.Fatal("expected instance to not have been rebooted")
		}
	}
}

func TestAccResourceInstance_disk(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.RawDisk(t, instanceName, testRegion),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "region", testRegion),

					resource.TestCheckResourceAttr(resName, "swap_size", "0"),
					resource.TestCheckResourceAttr(resName, "status", "offline"),
					resource.TestCheckResourceAttr(resName, "config.#", "0"),
					resource.TestCheckResourceAttr(resName, "disk.#", "1"),
					resource.TestCheckResourceAttr(resName, "disk.0.size", "3000"),
					resource.TestCheckResourceAttr(resName, "disk.0.label", "disk"),
					checkComputeInstanceDisk(&instance, "disk", 3000),
				),
			},
			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"resize_disk", "migration_type", "firewall_id"},
			},
		},
	})
}

func TestAccResourceInstance_diskImage(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.Disk(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "region", testRegion),
					// resource.TestCheckResourceAttr(resName, "kernel", "linode/latest-64bit"),

					resource.TestCheckResourceAttr(resName, "swap_size", "0"),
					resource.TestCheckResourceAttr(resName, "disk.0.size", "3000"),
					checkComputeInstanceDisk(&instance, "disk", 3000),
				),
			},

			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"resize_disk", "migration_type", "firewall_id"},
			},
		},
	})
}

func TestAccResourceInstance_diskPair(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	var instanceDisk linodego.InstanceDisk
	instanceName := acctest.RandomWithPrefix("tf_test")
	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.DiskMultiple(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "region", testRegion),
					// resource.TestCheckResourceAttr(resName, "kernel", "linode/latest-64bit"),

					resource.TestCheckResourceAttr(resName, "swap_size", "512"),
					checkInstanceDisks(&instance,
						testDisk("diska", testDiskSize(3000), testDiskExists(&instanceDisk)),
						testDisk("diskb", testDiskSize(512)),
					),
				),
			},

			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"resize_disk", "migration_type", "firewall_id", "available"},
			},
		},
	})
}

func TestAccResourceInstance_diskAndConfig(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.DiskConfig(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "region", testRegion),
					// resource.TestCheckResourceAttr(resName, "kernel", "linode/latest-64bit"),

					resource.TestCheckResourceAttr(resName, "swap_size", "0"),
					checkComputeInstanceConfigs(&instance,
						testConfig("config", testConfigKernel("linode/latest-64bit")),
					),
					checkComputeInstanceDisk(&instance, "disk", 3000),
				),
			},

			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"resize_disk", "migration_type", "firewall_id"},
			},
		},
	})
}

func TestAccResourceInstance_disksAndConfigs(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	var instanceDisk linodego.InstanceDisk

	instanceName := acctest.RandomWithPrefix("tf_test")

	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeTestCheckFunc(
			acceptance.CheckInstanceDestroy,
			acceptance.CheckVolumeDestroy,
		),
		ExternalProviders: acceptance.HttpExternalProviders,
		Steps: []resource.TestStep{
			{
				Config: tmpl.DiskConfigMultiple(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "region", testRegion),
					// resource.TestCheckResourceAttr(resName, "kernel", "linode/latest-64bit"),

					resource.TestCheckResourceAttr(resName, "swap_size", "512"),
					checkInstanceDiskExists(&instance, "diska", &instanceDisk),
					// TODO(displague) create checkInstanceDisks helper (like Configs)
					checkComputeInstanceDisk(&instance, "diska", 3000),
					checkComputeInstanceDisk(&instance, "diskb", 512),
					checkComputeInstanceConfigs(&instance,
						testConfig("configa", testConfigKernel("linode/latest-64bit"), testConfigSDADisk(&instanceDisk)),
						testConfig("configb", testConfigKernel("linode/grub2"), testConfigComments("won't boot"), testConfigSDBDisk(&instanceDisk)),
					),
				),
			},

			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"boot_config_label", "resize_disk", "migration_type", "firewall_id"},
			},
		},
	})
}

func TestAccResourceInstance_diskConfigDevicesExt(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance

	instanceName := acctest.RandomWithPrefix("tf_test")
	instanceType := "g6-standard-6"
	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeTestCheckFunc(
			acceptance.CheckInstanceDestroy,
			acceptance.CheckVolumeDestroy,
		),
		Steps: []resource.TestStep{
			{
				Config: tmpl.DiskConfigDevicesExt(t, instanceName, instanceType, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", instanceType),
					resource.TestCheckResourceAttr(resName, "region", testRegion),
					resource.TestCheckResourceAttr(resName, "config.0.devices.0.sda.0.disk_label", "boot"),
					resource.TestCheckResourceAttr(resName, "config.0.devices.0.sdb.0.disk_label", "swap"),
					resource.TestCheckResourceAttrSet(resName, "config.0.devices.0.sdk.0.volume_id"),
					checkComputeInstanceDisk(&instance, "boot", 3000),
					checkComputeInstanceDisk(&instance, "swap", 512),
				),
			},
			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"resize_disk", "migration_type", "firewall_id"},
			},
		},
	})
}

func TestAccResourceInstance_volumeAndConfig(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	volName := "linode_volume.foo"

	var instance linodego.Instance
	var instanceDisk linodego.InstanceDisk
	var volume linodego.Volume
	instanceName := acctest.RandomWithPrefix("tf_test")
	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.VolumeConfig(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					acceptance.CheckVolumeExists(volName, &volume),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "region", testRegion),
					// resource.TestCheckResourceAttr(resName, "kernel", "linode/latest-64bit"),

					resource.TestCheckResourceAttr(resName, "boot_config_label", "config"),
					checkInstanceDiskExists(&instance, "disk", &instanceDisk),
					// TODO(displague) create checkInstanceDisks helper (like Configs)
					checkComputeInstanceDisk(&instance, "disk", 3000),
					checkComputeInstanceConfigs(&instance,
						testConfig("config", testConfigKernel("linode/latest-64bit"), testConfigSDADisk(&instanceDisk), testConfigSDBVolume(&volume)),
					),
				),
			},

			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"resize_disk", "migration_type", "firewall_id"},
			},
		},
	})
}

func TestAccResourceInstance_privateImage(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	rootPass := acctest.RandString(16) + "!A1a"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.PrivateImage(t, instanceName, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "region", testRegion),

					checkInstanceDisks(&instance,
						testDisk("boot", testDiskSize(2800)),
						testDisk("swap", testDiskSize(512)),
						testDisk("logs", testDiskSize(512)),
					),
				),
			},

			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"resize_disk", "migration_type", "firewall_id"},
			},
		},
	})
}

func TestAccResourceInstance_noImage(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.NoImage(t, instanceName, testRegion),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "region", testRegion),
				),
			},

			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"resize_disk", "migration_type", "firewall_id"},
			},
		},
	})
}

func TestAccResourceInstance_updateSimple(t *testing.T) {
	t.Parallel()
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	resName := "linode_instance.foobar"
	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.Basic(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
				),
			},
			{
				Config: tmpl.Updates(t, instanceName, testRegion),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", fmt.Sprintf("%s_r", instanceName)),
				),
			},
		},
	})
}

func TestAccResourceInstance_resetRootPass(t *testing.T) {
	t.Parallel()

	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	resName := "linode_instance.foobar"

	rootPass := acctest.RandString(64)
	rootPassUpdated := rootPass + "updated"

	// We cannot compare root_pass directly since it is stored as a sensitive value in state,
	// so we capture the original value and assert it changes after the update.
	var originalRootPass string

	var originalInstanceID int

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.Basic(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),

					func(s *terraform.State) error {
						originalInstanceID = instance.ID
						return nil
					},

					resource.TestCheckResourceAttrWith(resName, "root_pass", func(v string) error {
						originalRootPass = v
						return nil
					}),
				),
			},
			{
				Config: tmpl.Basic(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPassUpdated),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),

					func(s *terraform.State) error {
						if instance.ID != originalInstanceID {
							return fmt.Errorf(
								"instance was recreated: original ID %d, new ID %d",
								originalInstanceID,
								instance.ID,
							)
						}
						return nil
					},

					resource.TestCheckResourceAttrWith(resName, "root_pass", func(v string) error {
						if v == originalRootPass {
							return fmt.Errorf("root_pass did not change")
						}
						return nil
					}),
				),
			},
		},
	})
}

func TestAccResourceInstance_updateMaintenancePolicy(t *testing.T) {
	t.Parallel()
	var instance linodego.Instance

	ctx := context.Background()
	client, err := acceptance.GetTestClient()
	require.NoError(t, err)
	region, err := acceptance.NewRegionSelector(ctx, client).
		WithCapabilities(linodego.CapabilityLinodes, linodego.CapabilityMaintenancePolicy).
		WithSiteType("core").
		AvailableForAccount(ctx, linodego.CapabilityLinodes).
		Random()
	require.NoError(t, err)

	instanceName := acctest.RandomWithPrefix("tf_test")
	resName := "linode_instance.foobar"
	rootPass := acctest.RandString(64)
	maintenancePolicyMigrate := "linode/migrate"
	maintenancePolicyPowerOnOff := "linode/power_off_on"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.MaintenancePolicy(t, instanceName, acceptance.PublicKeyMaterial, region, rootPass, maintenancePolicyMigrate),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "maintenance_policy", maintenancePolicyMigrate),
				),
			},
			{
				Config: tmpl.MaintenancePolicy(t, instanceName, acceptance.PublicKeyMaterial, region, rootPass, maintenancePolicyPowerOnOff),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "maintenance_policy", maintenancePolicyPowerOnOff),
				),
			},
		},
	})
}

func TestAccResourceInstance_configUpdate(t *testing.T) {
	t.Parallel()
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	resName := "linode_instance.foobar"

	// This test can occasionally fail while running the entire test suite in parallel
	acceptance.RunTestWithRetries(t, 3, func(t *acceptance.WrappedT) {
		resource.Test(t, resource.TestCase{
			PreCheck:                 func() { acceptance.PreCheck(t) },
			ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
			CheckDestroy:             acceptance.CheckInstanceDestroy,

			Steps: []resource.TestStep{
				{
					Config: tmpl.WithConfig(t, instanceName, testRegion),
					Check: resource.ComposeTestCheckFunc(
						acceptance.CheckInstanceExists(resName, &instance),
						resource.TestCheckResourceAttr(resName, "label", instanceName),

						resource.TestCheckResourceAttr(resName, "config.0.kernel", "linode/latest-64bit"),
						resource.TestCheckResourceAttr(resName, "config.0.root_device", "/dev/sda"),
						resource.TestCheckResourceAttr(resName, "config.0.helpers.0.network", "true"),
						resource.TestCheckResourceAttr(resName, "alerts.0.cpu", "60"),
					),
				},
				{
					Config: tmpl.ConfigUpdates(t, instanceName, testRegion),
					Check: resource.ComposeTestCheckFunc(
						acceptance.CheckInstanceExists(resName, &instance),
						resource.TestCheckResourceAttr(resName, "label", fmt.Sprintf("%s_r", instanceName)),

						// changed kernel, not label
						resource.TestCheckResourceAttr(resName, "config.0.label", "config"),
						resource.TestCheckResourceAttr(resName, "config.0.kernel", "linode/latest-32bit"),
						resource.TestCheckResourceAttr(resName, "config.0.root_device", "/dev/sda"),
						resource.TestCheckResourceAttr(resName, "config.0.helpers.0.network", "false"),
						resource.TestCheckResourceAttr(resName, "alerts.0.cpu", "80"),
					),
				},
			},
		})
	})
}

func TestAccResourceInstance_withACLPAlerts(t *testing.T) {
	t.Parallel()
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	resName := "linode_instance.foobar"

	client, err := acceptance.GetTestClient()
	if err != nil {
		t.Errorf("Error getting client: %s", err)
	}

	alerts, err := client.ListMonitorAlertDefinitions(context.Background(), "linode", nil)
	if err != nil {
		t.Errorf("Error listing monitor alert definitions: %s", err)
	}

	if len(alerts) == 0 {
		t.Skip("No ACLP alerts found, skipping test")
	}

	systemAlert := alerts[0].ID

	// This test can occasionally fail while running the entire test suite in parallel
	acceptance.RunTestWithRetries(t, 1, func(t *acceptance.WrappedT) {
		resource.Test(t, resource.TestCase{
			PreCheck:                 func() { acceptance.PreCheck(t) },
			ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
			CheckDestroy:             acceptance.CheckInstanceDestroy,

			Steps: []resource.TestStep{
				{
					Config: tmpl.WithAlerts(t, instanceName, testRegion, systemAlert),
					Check:  acceptance.CheckInstanceExists(resName, &instance),
					ConfigStateChecks: []statecheck.StateCheck{
						statecheck.ExpectKnownValue(
							resName,
							tfjsonpath.New("label"),
							knownvalue.StringExact(instanceName),
						),
						statecheck.ExpectKnownValue(
							resName,
							tfjsonpath.New("tags").AtSliceIndex(0),
							knownvalue.StringExact("tf_test"),
						),
						statecheck.ExpectKnownValue(
							resName,
							tfjsonpath.New("alerts").AtSliceIndex(0).AtMapKey("system_alerts"),
							knownvalue.SetSizeExact(1),
						),
						statecheck.ExpectKnownValue(
							resName,
							tfjsonpath.New("alerts").AtSliceIndex(0).AtMapKey("system_alerts"),
							knownvalue.SetExact([]knownvalue.Check{
								knownvalue.Int64Exact(int64(systemAlert)),
							}),
						),
					},
				},
				{
					Config: tmpl.AlertsUpdates(t, instanceName, testRegion),
					Check:  acceptance.CheckInstanceExists(resName, &instance),
					ConfigStateChecks: []statecheck.StateCheck{
						statecheck.ExpectKnownValue(
							resName,
							tfjsonpath.New("label"),
							knownvalue.StringExact(fmt.Sprintf("%s_r", instanceName)),
						),
						statecheck.ExpectKnownValue(
							resName,
							tfjsonpath.New("alerts").AtSliceIndex(0).AtMapKey("system_alerts"),
							knownvalue.SetSizeExact(0),
						),
					},
				},
			},
		})
	})
}

func TestAccResourceInstance_configPairUpdate(t *testing.T) {
	t.Parallel()

	config := linodego.InstanceConfig{}
	configA := linodego.InstanceConfig{}
	configB := linodego.InstanceConfig{}

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.WithConfig(t, instanceName, testRegion),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),

					resource.TestCheckResourceAttr(resName, "config.#", "1"),
					resource.TestCheckResourceAttr(resName, "config.0.label", "config"),
					resource.TestCheckResourceAttr(resName, "config.0.kernel", "linode/latest-64bit"),
					checkComputeInstanceConfigs(&instance,
						testConfig("config", testConfigExists(&config), testConfigKernel("linode/latest-64bit")),
					),
				),
			},
			{
				Config: tmpl.MultipleConfigs(t, instanceName, testRegion),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "region", testRegion),
					// resource.TestCheckResourceAttr(resName, "kernel", "linode/latest-64bit"),
					resource.TestCheckResourceAttr(resName, "config.#", "2"),
					resource.TestCheckResourceAttr(resName, "config.0.label", "configa"),
					resource.TestCheckResourceAttr(resName, "config.0.kernel", "linode/latest-64bit"),
					resource.TestCheckResourceAttr(resName, "config.1.label", "configb"),
					resource.TestCheckResourceAttr(resName, "config.1.kernel", "linode/latest-32bit"),

					resource.TestCheckResourceAttr(resName, "swap_size", "0"),
					checkComputeInstanceConfigs(&instance,
						testConfig("configa", testConfigExists(&configA), testConfigKernel("linode/latest-64bit")),
						testConfig("configb", testConfigExists(&configB), testConfigKernel("linode/latest-32bit")),
					),
				),
			},
			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"boot_config_label", "status", "resize_disk", "migration_type", "firewall_id"},
			},
			{
				Config: tmpl.WithConfig(t, instanceName, testRegion),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),

					resource.TestCheckResourceAttr(resName, "config.#", "1"),
					resource.TestCheckResourceAttr(resName, "config.0.label", "config"),
					resource.TestCheckResourceAttr(resName, "config.0.kernel", "linode/latest-64bit"),
					checkComputeInstanceConfigs(&instance,
						testConfig("config", testConfigExists(&config), testConfigKernel("linode/latest-64bit")),
					),
				),
			},
			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"boot_config_label", "status", "resize_disk", "migration_type", "firewall_id"},
			},
			{
				Config: tmpl.ConfigsAllUpdated(t, instanceName, testRegion),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "region", testRegion),
					// resource.TestCheckResourceAttr(resName, "kernel", "linode/latest-64bit"),

					resource.TestCheckResourceAttr(resName, "swap_size", "0"),
					checkComputeInstanceConfigs(&instance,
						testConfig("configb", testConfigKernel("linode/latest-64bit")),
						testConfig("configa", testConfigKernel("linode/latest-32bit")),
						testConfig("configc", testConfigKernel("linode/latest-64bit")),
					),
				),
			},
		},
	})
}

func TestAccResourceInstance_upsizeWithoutDisk(t *testing.T) {
	t.Parallel()
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	resName := "linode_instance.foobar"
	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.WithType(t, instanceName, acceptance.PublicKeyMaterial, "g6-nanode-1", testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "specs.0.disk", "25600"),
					checkInstanceDisks(&instance,
						testDiskByFS(linodego.FilesystemExt4, testDiskSize(25344)),
						testDiskByFS(linodego.FilesystemSwap, testDiskSize(256)),
					),
				),
			},
			{
				Config: tmpl.WithType(t, instanceName, acceptance.PublicKeyMaterial, "g6-standard-1", testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "specs.0.disk", "51200"),
					checkInstanceDisks(&instance,
						testDiskByFS(linodego.FilesystemExt4, testDiskSize(25344)),
						testDiskByFS(linodego.FilesystemSwap, testDiskSize(256)),
					),
				),
			},
		},
	})
}

func TestAccResourceInstance_diskRawResize(t *testing.T) {
	t.Parallel()
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	resName := "linode_instance.foobar"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			// Start off with a Linode 1024
			{
				Config: tmpl.RawDisk(t, instanceName, testRegion),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "specs.0.disk", "25600"),
					resource.TestCheckResourceAttr(resName, "config.#", "0"),
					resource.TestCheckResourceAttr(resName, "disk.#", "1"),
					resource.TestCheckResourceAttr(resName, "disk.0.size", "3000"),
					resource.TestCheckResourceAttr(resName, "disk.0.label", "disk"),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "swap_size", "0"),
					checkInstanceDisks(&instance, testDisk("disk", testDiskSize(3000))),
				),
			},
			// Bump it to a 2048, and expand the disk
			{
				Config: tmpl.RawDiskExpanded(t, instanceName, testRegion),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "specs.0.disk", "51200"),
					resource.TestCheckResourceAttr(resName, "config.#", "0"),
					resource.TestCheckResourceAttr(resName, "disk.#", "1"),
					resource.TestCheckResourceAttr(resName, "disk.0.size", "6000"),
					resource.TestCheckResourceAttr(resName, "disk.0.label", "disk"),
					resource.TestCheckResourceAttr(resName, "type", "g6-standard-1"),
					resource.TestCheckResourceAttr(resName, "swap_size", "0"),
					checkInstanceDisks(&instance, testDisk("disk", testDiskSize(6000))),
				),
			},
		},
	})
}

func TestAccResourceInstance_tag(t *testing.T) {
	t.Parallel()
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	resName := "linode_instance.foobar"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			// Start off with a single tag
			{
				Config: tmpl.Tag(t, instanceName, testRegion),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "tags.#", "1"),
					resource.TestCheckResourceAttr(resName, "tags.0", "tf_test"),
				),
			},
			// Apply updated tags
			{
				Config: tmpl.TagUpdate(t, instanceName, testRegion),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "tags.#", "2"),
					resource.TestCheckResourceAttr(resName, "tags.0", "tf_test"),
					resource.TestCheckResourceAttr(resName, "tags.1", "tf_test_2"),
				),
			},
			// Reapply with different case, expect no planned changes
			{
				Config:   tmpl.TagUpdateCaseChange(t, instanceName, testRegion),
				PlanOnly: true,
			},
			// Update the tags again, expect changes
			{
				Config: tmpl.Tag(t, instanceName, testRegion),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "tags.#", "1"),
					resource.TestCheckResourceAttr(resName, "tags.0", "tf_test"),
				),
			},
		},
	})
}

func TestAccResourceInstance_tagWithVolume(t *testing.T) {
	t.Parallel()

	var instance linodego.Instance

	label := acctest.RandomWithPrefix("tf_test")

	instanceResName := "linode_instance.foobar"
	volumeResName := "linode_volume.foobar"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.TagVolume(t, label, "tf_test", testRegion),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(instanceResName, &instance),
					resource.TestCheckResourceAttr(instanceResName, "tags.#", "1"),
					resource.TestCheckResourceAttr(instanceResName, "tags.0", "tf_test"),
				),
			},
			{
				Config: tmpl.TagVolume(t, label, "tf_test_updated", testRegion),
				Check: resource.ComposeTestCheckFunc(
					// Ensure the volume is not detached
					acceptance.CheckEventAbsent(volumeResName, "volume", linodego.ActionVolumeDetach),

					acceptance.CheckInstanceExists(instanceResName, &instance),
					resource.TestCheckResourceAttr(instanceResName, "tags.#", "1"),
					resource.TestCheckResourceAttr(instanceResName, "tags.0", "tf_test_updated"),
				),
			},
		},
	})
}

func TestAccResourceInstance_diskResize(t *testing.T) {
	t.Parallel()
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	resName := "linode_instance.foobar"
	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			// Start off with a Linode 1024
			{
				Config: tmpl.DiskConfig(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "specs.0.disk", "25600"),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "swap_size", "0"),
					resource.TestCheckResourceAttr(resName, "disk.0.size", "3000"),
					checkComputeInstanceConfigs(&instance, testConfig("config", testConfigKernel("linode/latest-64bit"))),
					checkInstanceDisks(&instance, testDisk("disk", testDiskSize(3000))),
				),
			},
			// Increase disk size
			{
				Config: tmpl.DiskConfigResized(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "specs.0.disk", "25600"),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "swap_size", "0"),
					resource.TestCheckResourceAttr(resName, "disk.0.size", "6000"),
					checkComputeInstanceConfigs(&instance, testConfig("config", testConfigKernel("linode/latest-64bit"))),
					checkInstanceDisks(&instance, testDisk("disk", testDiskSize(6000))),
				),
			},
		},
	})
}

func TestAccResourceInstance_withDiskLinodeUpsize(t *testing.T) {
	t.Parallel()
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	resName := "linode_instance.foobar"
	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			// Start with g6-nanode-1
			{
				Config: tmpl.DiskConfig(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "specs.0.disk", "25600"),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "swap_size", "0"),
					resource.TestCheckResourceAttr(resName, "disk.0.size", "3000"),
					checkComputeInstanceConfigs(&instance, testConfig("config", testConfigKernel("linode/latest-64bit"))),
					checkInstanceDisks(&instance, testDisk("disk", testDiskSize(3000))),
				),
			},
			// Upsize to g6-standard-1 with fully allocated disk
			{
				Config: tmpl.DiskConfigExpanded(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "specs.0.disk", "51200"),
					resource.TestCheckResourceAttr(resName, "type", "g6-standard-1"),
					resource.TestCheckResourceAttr(resName, "swap_size", "0"),
					resource.TestCheckResourceAttr(resName, "disk.0.size", "51200"),
					checkComputeInstanceConfigs(&instance, testConfig("config", testConfigKernel("linode/latest-64bit"))),
					checkInstanceDisks(&instance, testDisk("disk", testDiskSize(51200))),
				),
			},
		},
	})
}

func TestAccResourceInstance_withDiskLinodeDownsize(t *testing.T) {
	t.Parallel()
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	resName := "linode_instance.foobar"
	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			// Start with g6-standard-1 with fully allocated disk
			{
				Config: tmpl.DiskConfigExpanded(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "specs.0.disk", "51200"),
					resource.TestCheckResourceAttr(resName, "type", "g6-standard-1"),
					resource.TestCheckResourceAttr(resName, "swap_size", "0"),
					resource.TestCheckResourceAttr(resName, "disk.0.size", "51200"),
					checkComputeInstanceConfigs(&instance, testConfig("config", testConfigKernel("linode/latest-64bit"))),
					checkInstanceDisks(&instance, testDisk("disk", testDiskSize(51200))),
				),
			},
			// Downsize to g6-nanode-1
			{
				Config: tmpl.DiskConfig(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "specs.0.disk", "25600"),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "swap_size", "0"),
					resource.TestCheckResourceAttr(resName, "disk.0.size", "3000"),
					checkComputeInstanceConfigs(&instance, testConfig("config", testConfigKernel("linode/latest-64bit"))),
					checkInstanceDisks(&instance, testDisk("disk", testDiskSize(3000))),
				),
			},
		},
	})
}

func TestAccResourceInstance_downsizeWithoutDisk(t *testing.T) {
	t.Parallel()

	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	resName := "linode_instance.foobar"
	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.WithType(t, instanceName, acceptance.PublicKeyMaterial, "g6-standard-1", testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					checkInstanceDisks(&instance,
						testDiskByFS(linodego.FilesystemExt4, testDiskSize(50944)),
						testDiskByFS(linodego.FilesystemSwap, testDiskSize(256)),
					),
				),
			},
			{
				Config: tmpl.WithType(t, instanceName, acceptance.PublicKeyMaterial, "g6-nanode-1", testRegion, rootPass),
				ExpectError: regexp.MustCompile(
					"insufficient disk capacity"),
			},
		},
	})
}

func TestAccResourceInstance_fullDiskSwapUpsize(t *testing.T) {
	t.Parallel()

	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	stackScriptName := acctest.RandomWithPrefix("tf_test")
	resName := "linode_instance.foobar"
	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.FullDisk(t, instanceName, acceptance.PublicKeyMaterial, stackScriptName, testRegion, 256, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					checkInstanceDisks(&instance,
						testDiskByFS(linodego.FilesystemExt4, testDiskSize(25344)),
						testDiskByFS(linodego.FilesystemSwap, testDiskSize(256)),
					),
				),
			},
			{
				PreConfig: func() {
					ctx := context.Background()
					client := acceptance.GetSSHClient(t, "root", instance.IPv4[0].String())

					defer client.Close()
					ss, err := client.NewSession()
					if err != nil {
						t.Fatalf("failed to establish SSH session: %s", err)
					}

					ctx, cancel := context.WithTimeout(ctx, time.Minute)
					defer cancel()

					ticker := time.NewTicker(500 * time.Millisecond)
					defer ticker.Stop()

					for {
						select {
						case <-ticker.C:
							buf := new(bytes.Buffer)
							ss.Stdout = buf
							ss.Run("[[ $(df /dev/sda --block-size=1 | tail -n-1 | awk '{print $5}') == '100%' ]] && echo 1 || echo 0")

							if buf.String() == "1" {
								return
							}

						case <-ctx.Done():
							return
						}
					}
				},
				Config:      tmpl.FullDisk(t, instanceName, acceptance.PublicKeyMaterial, stackScriptName, testRegion, 512, rootPass),
				ExpectError: regexp.MustCompile("Error waiting for resize of Instance \\d+ Disk \\d+"),
			},
		},
	})
}

func TestAccResourceInstance_swapUpsize(t *testing.T) {
	t.Parallel()

	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	resName := "linode_instance.foobar"
	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.WithSwapSize(t, instanceName, acceptance.PublicKeyMaterial, testRegion, 256, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					checkInstanceDisks(&instance,
						testDiskByFS(linodego.FilesystemExt4, testDiskSize(25344)),
						testDiskByFS(linodego.FilesystemSwap, testDiskSize(256)),
					),
				),
			},
			{
				Config: tmpl.WithSwapSize(t, instanceName, acceptance.PublicKeyMaterial, testRegion, 512, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					checkInstanceDisks(&instance,
						testDiskByFS(linodego.FilesystemExt4, testDiskSize(25088)),
						testDiskByFS(linodego.FilesystemSwap, testDiskSize(512)),
					),
				),
			},
		},
	})
}

func TestAccResourceInstance_swapDownsize(t *testing.T) {
	t.Parallel()

	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	resName := "linode_instance.foobar"

	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.WithSwapSize(t, instanceName, acceptance.PublicKeyMaterial, testRegion, 512, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					checkInstanceDisks(&instance,
						testDiskByFS(linodego.FilesystemExt4, testDiskSize(25088)),
						testDiskByFS(linodego.FilesystemSwap, testDiskSize(512)),
					),
				),
			},
			{
				Config: tmpl.WithSwapSize(t, instanceName, acceptance.PublicKeyMaterial, testRegion, 256, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					checkInstanceDisks(&instance,
						testDiskByFS(linodego.FilesystemExt4, testDiskSize(25344)),
						testDiskByFS(linodego.FilesystemSwap, testDiskSize(256)),
					),
				),
			},
		},
	})
}

func TestAccResourceInstance_diskResizeAndExpanded(t *testing.T) {
	t.Parallel()
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	resName := "linode_instance.foobar"
	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			// Start off with a Linode 1024
			{
				Config: tmpl.DiskConfig(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "specs.0.disk", "25600"),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "swap_size", "0"),
					resource.TestCheckResourceAttr(resName, "disk.0.size", "3000"),
					checkComputeInstanceConfigs(&instance, testConfig("config", testConfigKernel("linode/latest-64bit"))),
					checkInstanceDisks(&instance, testDisk("disk", testDiskSize(3000))),
				),
			},

			// Bump to 2048 and expand disk
			{
				Config: tmpl.DiskConfigResizedExpanded(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "specs.0.disk", "51200"),
					resource.TestCheckResourceAttr(resName, "type", "g6-standard-1"),

					resource.TestCheckResourceAttr(resName, "swap_size", "0"),
					resource.TestCheckResourceAttr(resName, "disk.0.size", "6000"),

					checkComputeInstanceConfigs(&instance, testConfig("config", testConfigKernel("linode/latest-64bit"))),
					checkInstanceDisks(&instance, testDisk("disk", testDiskSize(6000))),
				),
			},
		},
	})
}

func TestAccResourceInstance_diskSlotReorder(t *testing.T) {
	t.Parallel()
	var (
		instance     linodego.Instance
		instanceDisk linodego.InstanceDisk
	)
	instanceName := acctest.RandomWithPrefix("tf_test")
	resName := "linode_instance.foobar"
	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			// Start off with a Linode 1024
			{
				Config: tmpl.DiskConfig(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "specs.0.disk", "25600"),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					checkInstanceDisks(&instance, testDisk("disk", testDiskExists(&instanceDisk), testDiskSize(3000))),
					checkComputeInstanceConfigs(&instance, testConfig("config", testConfigKernel("linode/latest-64bit"), testConfigSDADisk(&instanceDisk))),
					resource.TestCheckResourceAttrSet(resName, "config.0.devices.0.sda.0.disk_id"),
					resource.TestCheckResourceAttr(resName, "config.0.devices.0.sdb.#", "0"),
					resource.TestCheckResourceAttr(resName, "swap_size", "0"),
					checkComputeInstanceConfigs(&instance, testConfig("config", testConfigKernel("linode/latest-64bit"))),
				),
			},
			// Add a disk, reorder the disks
			{
				Config: tmpl.DiskConfigReordered(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPass),
				Check: resource.ComposeAggregateTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "specs.0.disk", "51200"),
					resource.TestCheckResourceAttr(resName, "type", "g6-standard-1"),
					resource.TestCheckResourceAttr(resName, "disk.0.size", "3000"),
					resource.TestCheckResourceAttr(resName, "disk.0.label", "disk"),
					resource.TestCheckResourceAttrSet(resName, "disk.0.id"),
					resource.TestCheckResourceAttr(resName, "disk.1.size", "3000"),
					resource.TestCheckResourceAttr(resName, "disk.1.label", "diskb"),
					resource.TestCheckResourceAttrSet(resName, "disk.1.id"),
					resource.TestCheckResourceAttr(resName, "config.0.label", "config"),
					resource.TestCheckResourceAttr(resName, "config.0.kernel", "linode/latest-64bit"),
					resource.TestCheckResourceAttrSet(resName, "config.0.devices.0.sda.0.disk_id"),
					resource.TestCheckResourceAttrSet(resName, "config.0.devices.0.sdb.0.disk_id"),
					resource.TestCheckResourceAttr(resName, "config.0.devices.0.sdc.#", "0"),
					resource.TestCheckResourceAttrPair(resName, "config.0.devices.0.sda.0.disk_id", resName, "disk.1.id"),
					resource.TestCheckResourceAttrPair(resName, "config.0.devices.0.sdb.0.disk_id", resName, "disk.0.id"),

					resource.TestCheckResourceAttr(resName, "swap_size", "0"),
					resource.TestCheckResourceAttr(resName, "status", "running"),
				),
			},
		},
	})
}

func TestAccResourceInstance_privateNetworking(t *testing.T) {
	t.Parallel()
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	resName := "linode_instance.foobar"
	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.PrivateNetworking(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					checkInstancePrivateNetworkAttributes("linode_instance.foobar"),
					resource.TestCheckResourceAttr(resName, "private_ip", "true"),
				),
			},
		},
	})
}

func TestAccResourceInstance_stackScriptInstance(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	rootPass := acctest.RandString(16) + "!A1a"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.StackScript(t, instanceName, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "image", acceptance.TestImageLatest),
					resource.TestCheckResourceAttr(resName, "region", testRegion),
				),
			},

			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       false,
				ImportStateVerifyIgnore: []string{"root_pass", "authorized_keys", "image", "resize_disk", "migration_type", "firewall_id"},
			},
		},
	})
}

func TestAccResourceInstance_diskImageUpdate(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	rootPass := acctest.RandString(16) + "!A1a"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.DiskBootImage(t, instanceName, acceptance.TestImagePrevious, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName)),
			},
			{
				Config: tmpl.DiskBootImage(t, instanceName, acceptance.TestImageLatest, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					// resource was tainted for recreation due to change of disk.0.image, marked
					// with ForceNew.
					acceptance.CheckResourceAttrNotEqual(resName, "id", strconv.Itoa(instance.ID)),
				),
			},

			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       false,
				ImportStateVerifyIgnore: []string{"root_pass", "authorized_keys", "image", "resize_disk", "migration_type", "firewall_id"},
			},
		},
	})
}

func TestAccResourceInstance_stackScriptDisk(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.DiskStackScript(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
				),
			},
		},
	})
}

func TestAccResourceInstance_typeChangeDiskImplicit(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"

	var instance linodego.Instance
	// oldDiskSize := 0

	instanceName := acctest.RandomWithPrefix("tf_test")
	rootPass := acctest.RandString(16) + "!A1a"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			// Create an initial instance
			{
				Config: tmpl.TypeChangeDisk(t, instanceName, "g6-nanode-1", testRegion, true, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
				),
			},
			// Upsize the instance and disk
			{
				Config: tmpl.TypeChangeDisk(t, instanceName, "g6-standard-1", testRegion, true, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-standard-1"),
				),
			},
			// Attempt a downsize
			{
				Config:      tmpl.TypeChangeDisk(t, instanceName, "g6-nanode-1", testRegion, true, rootPass),
				ExpectError: regexp.MustCompile("Did you try to resize a linode with implicit"),
			},
		},
	})
}

func TestAccResourceInstance_typeChangeDiskExplicit(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			// Create an instance with explicit disks
			{
				Config: tmpl.TypeChangeDiskExplicit(t, instanceName, "g6-nanode-1", testRegion, false),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
				),
			},
			// Attempt to resize the instance and disk and expect an error
			{
				Config:      tmpl.TypeChangeDiskExplicit(t, instanceName, "g6-standard-1", testRegion, true),
				ExpectError: regexp.MustCompile("all of `image,resize_disk` must be specified"),
			},
			// Resize only the instance
			{
				Config: tmpl.TypeChangeDiskExplicit(t, instanceName, "g6-standard-1", testRegion, false),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-standard-1"),
				),
			},
		},
	})
}

func TestAccResourceInstance_typeChangeNoDisks(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			// Create an instance with explicit disks
			{
				Config: tmpl.TypeChangeDiskNone(t, instanceName, "g6-nanode-1", testRegion, false),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
				),
			},
			// Attempt to resize the instance
			{
				Config: tmpl.TypeChangeDiskNone(t, instanceName, "g6-standard-1", testRegion, false),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-standard-1"),
				),
			},
			// Attempt to downsize the instance
			{
				Config: tmpl.TypeChangeDiskNone(t, instanceName, "g6-nanode-1", testRegion, false),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
				),
			},
		},
	})
}

func TestAccResourceInstance_powerStateUpdates(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	rootPass := acctest.RandString(16) + "!A1a"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.BootState(t, instanceName, testRegion, false, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "status", "offline"),
				),
			},
			{
				Config: tmpl.BootState(t, instanceName, testRegion, true, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "status", "running"),
				),
			},
			{
				Config: tmpl.BootState(t, instanceName, testRegion, false, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "status", "offline"),
				),
			},
			// Ensure an implicit reboot isn't triggered when booted == false
			{
				Config: tmpl.BootStateInterface(t, instanceName, testRegion, false, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "status", "offline"),
				),
			},
			{
				PreConfig: func() {
					client := acceptance.TestAccSDKv2Provider.Meta().(*helper.ProviderMeta).Client

					filter := &linodego.Filter{}
					filter.AddField(linodego.Eq, "action", linodego.ActionLinodeReboot)
					filter.AddField(linodego.Eq, "entity.id", instance.ID)
					filter.AddField(linodego.Eq, "entity.type", linodego.EntityLinode)
					jsonData, err := filter.MarshalJSON()
					if err != nil {
						t.Fatal(err)
					}

					events, err := client.ListEvents(context.Background(), &linodego.ListOptions{Filter: string(jsonData)})
					if err != nil {
						t.Fatal(err)
					}

					if len(events) > 0 {
						t.Fatal("found reboot event when no reboot was expected")
					}
				},
				Config: tmpl.BootStateInterface(t, instanceName, testRegion, false, rootPass),
			},
		},
	})
}

func TestAccResourceInstance_powerStateConfigUpdates(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.BootStateConfig(t, instanceName, testRegion, false, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "status", "offline"),
				),
			},
			{
				Config: tmpl.BootStateConfig(t, instanceName, testRegion, true, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "status", "running"),
				),
			},
			{
				Config: tmpl.BootStateConfig(t, instanceName, testRegion, false, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "status", "offline"),
				),
			},
		},
	})
}

func TestAccResourceInstance_powerStateConfigBooted(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.BootStateConfig(t, instanceName, testRegion, true, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "status", "running"),
				),
			},
		},
	})
}

func TestAccResourceInstance_powerStateBooted(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	rootPass := acctest.RandString(16) + "!A1a"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.BootState(t, instanceName, testRegion, true, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "status", "running"),
				),
			},
		},
	})
}

func TestAccResourceInstance_powerStateNoImage(t *testing.T) {
	t.Parallel()

	instanceName := acctest.RandomWithPrefix("tf_test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config:      tmpl.BootStateNoImage(t, instanceName, testRegion, true),
				ExpectError: regexp.MustCompile("booted requires an image or disk/config be defined"),
			},
		},
	})
}

func TestAccResourceInstance_ipv4Sharing(t *testing.T) {
	t.Parallel()

	// We need to manually override the region as IP sharing capabilities aren't
	// explicitly mentioned by the API.
	ctx := context.Background()
	client, err := acceptance.GetTestClient()
	if err != nil {
		t.Fatal(err)
	}
	region, err := acceptance.NewRegionSelector(ctx, client).
		WithCapabilities(linodego.CapabilityLinodes).
		WithSiteType("core").
		FilteredBy(func(region linodego.Region) bool {
			return region.ID == "us-west"
		}).
		AvailableForAccount(ctx, linodego.CapabilityLinodes).
		Random()
	if err != nil {
		t.Fatal(err)
	}

	failoverResName := "linode_instance.failover"

	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config:      tmpl.IPv4SharingBadInput(t, instanceName, region),
				ExpectError: regexp.MustCompile("expected ipv4 address, got"),
			},
			{
				Config: tmpl.IPv4Sharing(t, instanceName, region),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(failoverResName, &instance),
					resource.TestCheckResourceAttr(failoverResName, "shared_ipv4.#", "1"),
					resource.TestCheckResourceAttrSet(failoverResName, "shared_ipv4.0"),
				),
			},
			{
				Config: tmpl.IPv4SharingAllocation(t, instanceName, region),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(failoverResName, &instance),
					resource.TestCheckResourceAttr(failoverResName, "shared_ipv4.#", "1"),
					resource.TestCheckResourceAttrSet(failoverResName, "shared_ipv4.0"),
				),
			},
			{
				Config: tmpl.IPv4SharingEmpty(t, instanceName, region),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(failoverResName, &instance),
					resource.TestCheckResourceAttr(failoverResName, "shared_ipv4.#", "0"),
				),
			},
		},
	})
}

func TestAccResourceInstance_userData(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")

	ctx := context.Background()
	client, err := acceptance.GetTestClient()
	if err != nil {
		t.Fatal(err)
	}
	region, err := acceptance.NewRegionSelector(ctx, client).
		WithCapabilities(linodego.CapabilityMetadata).
		WithSiteType("core").
		Random()
	if err != nil {
		t.Fatal(err)
	}

	rootPass := acctest.RandString(64)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.UserData(t, instanceName, region, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "image", acceptance.TestImageLatest),
					resource.TestCheckResourceAttr(resName, "region", region),

					resource.TestCheckResourceAttr(resName, "has_user_data", "true"),
				),
			},
			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"root_pass", "authorized_keys", "image", "resize_disk", "metadata", "migration_type", "firewall_id"},
			},
		},
	})
}

func TestAccResourceInstance_requestQuantity(t *testing.T) {
	t.Skip("firewall no longer available in old test provider")
	t.Parallel()

	const maxRequestsPerSecond = 3.0

	// We need to make sure we're not running into a race condition here
	var numRequestsLock sync.Mutex
	numRequests := 0
	var startTime time.Time

	instanceName := acctest.RandomWithPrefix("tf_test")

	provider, providerMap := acceptance.CreateTestProvider()

	rootPass := acctest.RandString(64)

	acceptance.ModifyProviderMeta(provider,
		func(ctx context.Context, _ *schema.ResourceData, config *helper.ProviderMeta) error {
			config.Client.OnBeforeRequest(func(request *linodego.Request) error {
				if startTime.IsZero() {
					startTime = time.Now()
				}

				numRequestsLock.Lock()
				defer numRequestsLock.Unlock()
				numRequests++

				return nil
			})

			return nil
		})

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { acceptance.PreCheck(t) },
		Providers:         providerMap,
		ExternalProviders: acceptance.HttpExternalProviders,
		Steps: []resource.TestStep{
			{
				// Provision a bunch of Linodes and wait for them to boot into an image
				Config: tmpl.ManyLinodes(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPass),
			},
			{
				PreConfig: func() {
					requestsPerSecond := (float64(numRequests) / float64(time.Since(startTime).Seconds()))

					t.Logf("\n[INFO] results from 12 linode parallel creation:\n"+
						"total requests: %d\nfrequency: ~%f requests/second\n", numRequests, requestsPerSecond)

					if requestsPerSecond > maxRequestsPerSecond {
						t.Fatalf("too many requests: %f > %f", requestsPerSecond, maxRequestsPerSecond)
					}
				},
				Config: tmpl.ManyLinodes(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPass),
			},
		},
	})
}

func TestAccResourceInstance_firewallOnCreation(t *testing.T) {
	t.Parallel()

	instanceResourceName := "linode_instance.foobar"
	firewallResourceName := "linode_firewall.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")

	ctx := context.Background()
	client, err := acceptance.GetTestClient()
	if err != nil {
		t.Fatal(err)
	}
	region, err := acceptance.NewRegionSelector(ctx, client).
		WithCapabilities(linodego.CapabilityCloudFirewall).
		WithSiteType("core").
		Random()
	rootPass := acctest.RandString(64)
	if err != nil {
		t.Fatal(err)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.FirewallOnCreation(t, instanceName, region, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(instanceResourceName, &instance),
				),
			},
			{
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(
						firewallResourceName,
						"devices.0.label",
						instanceResourceName,
						"label",
					),
				),
			},
			{
				ResourceName:            instanceResourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"root_pass", "authorized_keys", "image", "resize_disk", "firewall_id", "migration_type"},
			},
		},
	})
}

func TestAccResourceInstance_VPCInterface(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf-test")
	rootPass := acctest.RandString(16) + "!A1a"

	acceptance.RunTestWithRetries(t, 3, func(t *acceptance.WrappedT) {
		resource.Test(t, resource.TestCase{
			PreCheck:                 func() { acceptance.PreCheck(t) },
			ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
			CheckDestroy:             acceptance.CheckInstanceDestroy,

			Steps: []resource.TestStep{
				{
					Config: tmpl.VPCInterface(t, instanceName, testRegion, rootPass),
					Check: resource.ComposeTestCheckFunc(
						acceptance.CheckInstanceExists(resName, &instance),
						resource.TestCheckResourceAttr(resName, "label", instanceName),
						resource.TestCheckResourceAttr(resName, "region", testRegion),
						resource.TestCheckResourceAttr(resName, "image", acceptance.TestImageLatest),
						resource.TestCheckResourceAttr(resName, "config.0.interface.#", "1"),
						resource.TestCheckResourceAttr(resName, "config.0.interface.0.purpose", "vpc"),

						resource.TestCheckResourceAttr(resName, "config.0.interface.0.ipv4.0.vpc", "10.0.4.150"),
						resource.TestCheckResourceAttr(resName, "config.0.interface.0.ip_ranges.0", "10.0.4.100/32"),
						resource.TestCheckResourceAttrSet(resName, "config.0.interface.0.ipv4.0.nat_1_1"),
					),
				},
				{
					ResourceName:      resName,
					ImportState:       true,
					ImportStateVerify: true,
					ImportStateVerifyIgnore: []string{
						"root_pass",
						"image",
						"interface",
						"resize_disk",
						"migration_type",
						"firewall_id",
						"capabilities",
					},
				},
			},
		})
	})
}

func TestAccResourceInstance_VPCPublicInterfacesAddRemoveSwap(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf-test")
	rootPass := acctest.RandString(16) + "!A1a"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.PublicInterface(t, instanceName, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "region", testRegion),
					resource.TestCheckResourceAttr(resName, "image", acceptance.TestImageLatest),
					resource.TestCheckResourceAttr(resName, "config.0.interface.#", "1"),
					resource.TestCheckResourceAttr(resName, "config.0.interface.0.purpose", "public"),
				),
			},
			{
				Config: tmpl.PublicAndVPCInterfaces(t, instanceName, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "region", testRegion),
					resource.TestCheckResourceAttr(resName, "image", acceptance.TestImageLatest),
					resource.TestCheckResourceAttr(resName, "config.0.interface.#", "2"),
					resource.TestCheckResourceAttr(resName, "config.0.interface.0.purpose", "public"),
					resource.TestCheckResourceAttr(resName, "config.0.interface.1.purpose", "vpc"),
				),
			},
			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"root_pass", "image", "interface", "resize_disk", "migration_type", "firewall_id"},
			},
			{
				Config: tmpl.VPCAndPublicInterfaces(t, instanceName, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "region", testRegion),
					resource.TestCheckResourceAttr(resName, "image", acceptance.TestImageLatest),
					resource.TestCheckResourceAttr(resName, "config.0.interface.#", "2"),
					resource.TestCheckResourceAttr(resName, "config.0.interface.0.purpose", "vpc"),
					resource.TestCheckResourceAttr(resName, "config.0.interface.1.purpose", "public"),
				),
			},
			{
				Config: tmpl.PublicInterface(t, instanceName, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "region", testRegion),
					resource.TestCheckResourceAttr(resName, "image", acceptance.TestImageLatest),
					resource.TestCheckResourceAttr(resName, "config.0.interface.#", "1"),
					resource.TestCheckResourceAttr(resName, "config.0.interface.0.purpose", "public"),
				),
			},
			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"root_pass", "image", "interface", "resize_disk", "migration_type", "firewall_id"},
			},
		},
	})
}

func TestAccResourceInstance_migration(t *testing.T) {
	acceptance.LongRunningTest(t)

	t.Parallel()

	rootPass := acctest.RandString(64)

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")

	// Resolve a region to migrate to
	ctx := context.Background()
	client, err := acceptance.GetTestClient()
	if err != nil {
		t.Fatal(err)
	}
	targetRegion, err := acceptance.NewRegionSelector(ctx, client).
		WithCapabilities(linodego.CapabilityLinodes).
		WithSiteType("core").
		FilteredBy(func(region linodego.Region) bool { return region.ID != testRegion }).
		AvailableForAccount(ctx, linodego.CapabilityLinodes).
		Random()
	if err != nil {
		t.Fatal(err)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.Basic(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "image", acceptance.TestImageLatest),
					resource.TestCheckResourceAttr(resName, "region", testRegion),
				),
			},
			{
				Config: tmpl.Basic(t, instanceName, acceptance.PublicKeyMaterial, targetRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "image", acceptance.TestImageLatest),
					resource.TestCheckResourceAttr(resName, "region", targetRegion),
				),
			},
			// TODO: Add logic for testing warm migrations once possible
			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"root_pass", "authorized_keys", "image", "resize_disk", "metadata", "migration_type", "firewall_id"},
			},
		},
	})
}

func TestAccResourceInstance_withPG(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	testLabel := acctest.RandomWithPrefix("tf_test")

	pgIDs := []string{"g1"}

	// Resolve a region with support for PGs
	ctx := context.Background()
	client, err := acceptance.GetTestClient()
	if err != nil {
		t.Fatal(err)
	}
	targetRegion, err := acceptance.NewRegionSelector(ctx, client).
		WithCapabilities(linodego.CapabilityLinodes, linodego.CapabilityPlacementGroup).
		WithSiteType("core").
		AvailableForAccount(ctx, linodego.CapabilityLinodes).
		Random()
	if err != nil {
		t.Fatal(err)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.WithPG(t, testLabel, targetRegion, "g1", pgIDs),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", testLabel),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "region", targetRegion),

					resource.TestCheckResourceAttr(resName, "placement_group.#", "1"),
					resource.TestCheckResourceAttrSet(resName, "placement_group.0.id"),
					resource.TestCheckResourceAttr(resName, "placement_group.0.label", testLabel+"-g1"),
					resource.TestCheckResourceAttr(resName, "placement_group.0.placement_group_type", "anti_affinity:local"),
					resource.TestCheckResourceAttr(resName, "placement_group.0.placement_group_policy", "flexible"),
				),
			},
			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"root_pass", "authorized_keys", "image", "resize_disk", "metadata", "migration_type"},
			},
		},
	})
}

func TestAccResourceInstance_pgAssignment(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	testLabel := acctest.RandomWithPrefix("tf_test")

	pgIDs := []string{"g1", "g2"}

	// Resolve a region with support for PGs
	ctx := context.Background()
	client, err := acceptance.GetTestClient()
	if err != nil {
		t.Fatal(err)
	}
	testRegion, err := acceptance.NewRegionSelector(ctx, client).
		WithCapabilities(linodego.CapabilityLinodes, linodego.CapabilityPlacementGroup).
		WithSiteType("core").
		AvailableForAccount(ctx, linodego.CapabilityLinodes).
		Random()
	if err != nil {
		t.Fatal(err)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,
		Steps: []resource.TestStep{
			// Create the instance with a PG
			{
				Config: tmpl.WithPG(t, testLabel, testRegion, "", pgIDs),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", testLabel),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "region", testRegion),

					resource.TestCheckResourceAttr(resName, "placement_group.#", "0"),
				),
			},

			// Assign the instance to a PG
			{
				Config: tmpl.WithPG(t, testLabel, testRegion, "g1", pgIDs),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", testLabel),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "region", testRegion),

					resource.TestCheckResourceAttr(resName, "placement_group.#", "1"),
					resource.TestCheckResourceAttrSet(resName, "placement_group.0.id"),
					resource.TestCheckResourceAttr(resName, "placement_group.0.label", testLabel+"-g1"),
					resource.TestCheckResourceAttr(resName, "placement_group.0.placement_group_type", "anti_affinity:local"),
					resource.TestCheckResourceAttr(resName, "placement_group.0.placement_group_policy", "flexible"),
				),
			},

			// Reassign the instance to another PG
			{
				Config: tmpl.WithPG(t, testLabel, testRegion, "g2", pgIDs),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", testLabel),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "region", testRegion),

					resource.TestCheckResourceAttr(resName, "placement_group.#", "1"),
					resource.TestCheckResourceAttrSet(resName, "placement_group.0.id"),
					resource.TestCheckResourceAttr(resName, "placement_group.0.label", testLabel+"-g2"),
					resource.TestCheckResourceAttr(resName, "placement_group.0.placement_group_type", "anti_affinity:local"),
					resource.TestCheckResourceAttr(resName, "placement_group.0.placement_group_policy", "flexible"),
				),
			},

			// Unassign the instance from the PG
			{
				Config: tmpl.WithPG(t, testLabel, testRegion, "", pgIDs),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", testLabel),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "region", testRegion),

					resource.TestCheckResourceAttr(resName, "placement_group.#", "0"),
				),
			},
			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"root_pass", "authorized_keys", "image", "resize_disk", "metadata", "migration_type"},
			},
		},
	})
}

func TestAccResourceInstance_diskEncryption(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf_test")
	rootPass := acctest.RandString(64)

	// Resolve a region that supports disk encryption
	ctx := context.Background()
	client, err := acceptance.GetTestClient()
	if err != nil {
		t.Fatal(err)
	}
	targetRegion, err := acceptance.NewRegionSelector(ctx, client).
		WithCapabilities(linodego.CapabilityLinodes, linodego.CapabilityDiskEncryption).
		WithSiteType("core").
		AvailableForAccount(ctx, linodego.CapabilityLinodes).
		Random()
	if err != nil {
		t.Fatal(err)
	}

	encryptionEnabled := linodego.InstanceDiskEncryptionEnabled
	encryptionDisabled := linodego.InstanceDiskEncryptionDisabled

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.DiskEncryption(
					t,
					instanceName,
					targetRegion,
					rootPass,
					&encryptionEnabled,
				),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "image", acceptance.TestImageLatest),
					resource.TestCheckResourceAttr(resName, "region", targetRegion),
					resource.TestCheckResourceAttr(resName, "disk_encryption", "enabled"),
				),
			},
			{
				Config: tmpl.DiskEncryption(
					t,
					instanceName,
					targetRegion,
					rootPass,
					&encryptionDisabled,
				),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "image", acceptance.TestImageLatest),
					resource.TestCheckResourceAttr(resName, "region", targetRegion),
					resource.TestCheckResourceAttr(resName, "disk_encryption", "disabled"),
				),
			},

			// Make sure the instance is not recreated when disk_encryption is not explicitly set.
			// This is necessary to prevent instances created pre-disk-encryption from being recreated.
			{
				Config: tmpl.DiskEncryption(
					t,
					instanceName,
					targetRegion,
					rootPass,
					nil,
				),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", instanceName),
					resource.TestCheckResourceAttr(resName, "type", "g6-nanode-1"),
					resource.TestCheckResourceAttr(resName, "image", acceptance.TestImageLatest),
					resource.TestCheckResourceAttr(resName, "region", targetRegion),
					resource.TestCheckResourceAttr(resName, "disk_encryption", "disabled"),
				),
			},

			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"root_pass", "authorized_keys", "image", "resize_disk", "migration_type"},
			},
		},
	})
}

func TestAccResourceInstance_interfaceGenerationLegacy(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	instanceName := acctest.RandomWithPrefix("tf_test")
	rootPass := acctest.RandString(16) + "!A1a"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.ExplicitInterfaceGeneration(
					t,
					instanceName,
					testRegion,
					true,
					linodego.GenerationLegacyConfig,
					nil,
					rootPass,
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("label"),
						knownvalue.StringExact(instanceName),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("type"),
						knownvalue.StringExact("g6-nanode-1"),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("image"),
						knownvalue.StringExact(acceptance.TestImageLatest),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("region"),
						knownvalue.StringExact(testRegion),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("interface_generation"),
						knownvalue.StringExact(string(linodego.GenerationLegacyConfig)),
					),
				},
			},

			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"root_pass", "authorized_keys", "image", "resize_disk", "migration_type", "firewall_id", "capabilities"},
			},
		},
	})
}

func TestAccResourceInstance_interfaceGenerationLinode(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	instanceName := acctest.RandomWithPrefix("tf_test")
	rootPass := acctest.RandString(16) + "!A1a"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.ExplicitInterfaceGeneration(
					t,
					instanceName,
					testRegion,
					true,
					linodego.GenerationLinode,
					linodego.Pointer(true),
					rootPass,
				),
				ExpectError: regexp.MustCompile(
					"The Linode must have at least 1 interface defined to boot",
				),
			},
			{
				Config: tmpl.ExplicitInterfaceGeneration(
					t,
					instanceName,
					testRegion,
					false,
					linodego.GenerationLinode,
					linodego.Pointer(true),
					rootPass,
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("label"),
						knownvalue.StringExact(instanceName),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("type"),
						knownvalue.StringExact("g6-nanode-1"),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("image"),
						knownvalue.StringExact(acceptance.TestImageLatest),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("region"),
						knownvalue.StringExact(testRegion),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("interface_generation"),
						knownvalue.StringExact(string(linodego.GenerationLinode)),
					),
				},
			},
			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"root_pass", "authorized_keys", "image", "resize_disk", "migration_type", "firewall_id", "network_helper"},
			},
		},
	})
}

func TestAccResourceInstance_linodeInterfacesVPCIPv6(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf-test")
	rootPass := acctest.RandString(16) + "!A1a"

	ctx := context.Background()
	client, err := acceptance.GetTestClient()
	if err != nil {
		t.Fatal(err)
	}

	targetRegion, err := acceptance.NewRegionSelector(ctx, client).WithCapabilities(
		linodego.CapabilityLinodes,
		linodego.CapabilityLinodeInterfaces,
		linodego.CapabilityVPCs,
		linodego.CapabilityVPCDualStack,
	).WithSiteType("core").
		WithLinodePlans(ctx, "g6-nanode-1").
		AvailableForAccount(ctx, linodego.CapabilityLinodes).
		Random()
	if err != nil {
		t.Fatalf("Error getting region: %s", err)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.LinodeInterfacesVPCIPv6(t, instanceName, targetRegion, rootPass),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("interface_generation"),
						knownvalue.StringExact(string(linodego.GenerationLinode)),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("linode_interfaces").AtSliceIndex(0).
							AtMapKey("vpc").AtSliceIndex(0).
							AtMapKey("ipv6").AtSliceIndex(0).
							AtMapKey("is_public"),
						knownvalue.Bool(true),
					),
				},
				// linode_interfaces is not read back from the API, so verify
				// that the IPv6 configuration was applied on the interface itself.
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					func(*terraform.State) error {
						interfaces, err := client.ListInterfaces(ctx, instance.ID, nil)
						if err != nil {
							return fmt.Errorf("failed to list interfaces: %w", err)
						}

						if len(interfaces) != 1 || interfaces[0].VPC == nil {
							return fmt.Errorf("expected a single VPC interface, got %d interface(s)", len(interfaces))
						}

						ipv6 := interfaces[0].VPC.IPv6
						if ipv6.IsPublic == nil || !*ipv6.IsPublic {
							return fmt.Errorf("expected vpc.ipv6.is_public to be true, got %v", ipv6.IsPublic)
						}

						if len(ipv6.SLAAC) == 0 {
							return fmt.Errorf("expected at least one IPv6 SLAAC range on the VPC interface")
						}

						return nil
					},
				),
			},
		},
	})
}

func TestAccResourceInstance_interfaceVPCIPv6(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf-test")
	rootPass := acctest.RandString(64)

	ctx := context.Background()
	client, err := acceptance.GetTestClient()
	if err != nil {
		t.Fatal(err)
	}
	targetRegion, err := acceptance.NewRegionSelector(ctx, client).WithCapabilities(
		linodego.CapabilityLinodes,
		linodego.CapabilityVPCs,
		linodego.CapabilityVPCDualStack,
	).WithSiteType("core").AvailableForAccount(ctx, linodego.CapabilityLinodes).Random()
	if err != nil {
		log.Fatal(err)
	}
	ipv6Path := tfjsonpath.New("interface").
		AtSliceIndex(0).
		AtMapKey("ipv6").
		AtSliceIndex(0)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.InterfacesVPCIPv60(
					t,
					instanceName,
					targetRegion,
					rootPass,
				),
				Check: acceptance.CheckInstanceExists(resName, &instance),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resName,
						ipv6Path.AtMapKey("is_public"),
						knownvalue.Bool(false),
					),

					statecheck.ExpectKnownValue(
						resName,
						ipv6Path.AtMapKey("slaac"),
						knownvalue.ListSizeExact(1),
					),
					statecheck.ExpectKnownValue(
						resName,
						ipv6Path.
							AtMapKey("slaac").
							AtSliceIndex(0).
							AtMapKey("range"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resName,
						ipv6Path.
							AtMapKey("slaac").
							AtSliceIndex(0).
							AtMapKey("assigned_range"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resName,
						ipv6Path.
							AtMapKey("slaac").
							AtSliceIndex(0).
							AtMapKey("address"),
						knownvalue.NotNull(),
					),

					statecheck.ExpectKnownValue(
						resName,
						ipv6Path.
							AtMapKey("range"),
						knownvalue.ListSizeExact(1),
					),
					statecheck.ExpectKnownValue(
						resName,
						ipv6Path.
							AtMapKey("range").
							AtSliceIndex(0).
							AtMapKey("assigned_range"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resName,
						ipv6Path.
							AtMapKey("range").
							AtSliceIndex(0).
							AtMapKey("range"),
						knownvalue.NotNull(),
					),
				},
			},
			{
				Config: tmpl.InterfacesVPCIPv61(
					t,
					instanceName,
					targetRegion,
					rootPass,
				),
				Check: acceptance.CheckInstanceExists(resName, &instance),
				ConfigStateChecks: []statecheck.StateCheck{
					// interface[0].ipv6[0] public flag
					statecheck.ExpectKnownValue(
						resName,
						ipv6Path.
							AtMapKey("is_public"),
						knownvalue.Bool(true),
					),

					// slaac block (exactly one) with fields
					statecheck.ExpectKnownValue(
						resName,
						ipv6Path.AtMapKey("slaac"),
						knownvalue.ListSizeExact(1),
					),
					statecheck.ExpectKnownValue(
						resName,
						ipv6Path.
							AtMapKey("slaac").
							AtSliceIndex(0).
							AtMapKey("range"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resName,
						ipv6Path.
							AtMapKey("slaac").
							AtSliceIndex(0).
							AtMapKey("assigned_range"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resName,
						ipv6Path.
							AtMapKey("slaac").
							AtSliceIndex(0).
							AtMapKey("address"),
						knownvalue.NotNull(),
					),

					// range list (exactly two) with fields
					statecheck.ExpectKnownValue(
						resName,
						ipv6Path.
							AtMapKey("range"),
						knownvalue.ListSizeExact(2),
					),
					statecheck.ExpectKnownValue(
						resName,
						ipv6Path.
							AtMapKey("range").
							AtSliceIndex(0).
							AtMapKey("assigned_range"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resName,
						ipv6Path.
							AtMapKey("range").
							AtSliceIndex(0).
							AtMapKey("range"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resName,
						ipv6Path.
							AtMapKey("range").
							AtSliceIndex(1).
							AtMapKey("assigned_range"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resName,
						ipv6Path.
							AtMapKey("range").
							AtSliceIndex(1).
							AtMapKey("range"),
						knownvalue.NotNull(),
					),
				},
			},
			{
				ResourceName:            resName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"root_pass", "authorized_keys", "image", "resize_disk", "migration_type", "interface", "firewall_id"},
			},
		},
	})
}

func TestAccResourceInstance_configInterfaceVPCIPv6(t *testing.T) {
	t.Parallel()

	resName := "linode_instance.foobar"
	var instance linodego.Instance
	instanceName := acctest.RandomWithPrefix("tf-test")
	rootPass := acctest.RandString(64)

	ctx := context.Background()
	client, err := acceptance.GetTestClient()
	if err != nil {
		t.Fatal(err)
	}
	targetRegion, err := acceptance.NewRegionSelector(ctx, client).WithCapabilities(
		linodego.CapabilityLinodes,
		linodego.CapabilityVPCs,
	).WithSiteType("core").AvailableForAccount(ctx, linodego.CapabilityLinodes).Random()
	if err != nil {
		log.Fatal(err)
	}

	ipv6Path := tfjsonpath.New("config").
		AtSliceIndex(0).
		AtMapKey("interface").
		AtSliceIndex(0).
		AtMapKey("ipv6").
		AtSliceIndex(0)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.ConfigInterfacesVPCIPv6(
					t,
					instanceName,
					targetRegion,
					rootPass,
				),
				Check: acceptance.CheckInstanceExists(resName, &instance),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resName,
						ipv6Path.AtMapKey("slaac"),
						knownvalue.ListSizeExact(1),
					),
					statecheck.ExpectKnownValue(
						resName,
						ipv6Path.AtMapKey("slaac").AtSliceIndex(0).AtMapKey("range"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resName,
						ipv6Path.AtMapKey("slaac").AtSliceIndex(0).AtMapKey("assigned_range"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resName,
						ipv6Path.AtMapKey("slaac").AtSliceIndex(0).AtMapKey("address"),
						knownvalue.NotNull(),
					),

					statecheck.ExpectKnownValue(
						resName,
						ipv6Path.AtMapKey("range"),
						knownvalue.ListSizeExact(1),
					),
					statecheck.ExpectKnownValue(
						resName,
						ipv6Path.AtMapKey("range").AtSliceIndex(0).AtMapKey("assigned_range"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resName,
						ipv6Path.AtMapKey("range").AtSliceIndex(0).AtMapKey("range"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resName,
						// There seems to be a bug that causes reusing a path
						// to break bool checks under certain conditions.
						tfjsonpath.New("config").
							AtSliceIndex(0).
							AtMapKey("interface").
							AtSliceIndex(0).
							AtMapKey("ipv6").
							AtSliceIndex(0).
							AtMapKey("is_public"),
						knownvalue.Bool(true),
					),
				},
			},
			{
				ResourceName:      resName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"backups",
					"root_pass",
					"authorized_keys",
					"image",
					"resize_disk",
					"migration_type",
					"interface",
					"firewall_id",
				},
			},
		},
	})
}

func checkInstancePrivateNetworkAttributes(n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("should have found linode_instance resource %s", n)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("should have a Linode ID")
		}

		id, err := strconv.Atoi(rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("should have an integer Linode ID: %s", err)
		}

		client := acceptance.TestAccSDKv2Provider.Meta().(*helper.ProviderMeta).Client

		instanceIPs, err := client.GetInstanceIPAddresses(context.Background(), id)
		if err != nil {
			return err
		}
		if len(instanceIPs.IPv4.Private) == 0 {
			return fmt.Errorf("should have a private ip on Linode ID %d", id)
		}
		return nil
	}
}

type (
	testDiskFunc  func(disk linodego.InstanceDisk) error
	testDisksFunc func(disk []linodego.InstanceDisk) error
)

func testDisk(label string, diskTests ...testDiskFunc) testDisksFunc {
	return func(disks []linodego.InstanceDisk) error {
		for _, disk := range disks {
			if disk.Label == label {
				for _, test := range diskTests {
					if err := test(disk); err != nil {
						return err
					}
				}
				return nil
			}
		}
		return fmt.Errorf("should have found Instance disk with label: %s", label)
	}
}

func testDiskByFS(fs linodego.DiskFilesystem, diskTests ...testDiskFunc) testDisksFunc {
	return func(disks []linodego.InstanceDisk) error {
		for _, disk := range disks {
			if disk.Filesystem == fs {
				for _, test := range diskTests {
					if err := test(disk); err != nil {
						return err
					}
				}
				return nil
			}
		}
		return fmt.Errorf("should have found Instance disk with filesystem: %s", fs)
	}
}

func testDiskExists(diskPtr *linodego.InstanceDisk) testDiskFunc {
	return func(disk linodego.InstanceDisk) error {
		*diskPtr = disk
		return nil
	}
}

func testDiskSize(size int) testDiskFunc {
	return func(disk linodego.InstanceDisk) error {
		if disk.Size != size {
			return fmt.Errorf("should have matching sizes: %d != %d", disk.Size, size)
		}
		return nil
	}
}

func checkInstanceDisks(instance *linodego.Instance, disksTests ...testDisksFunc) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := acceptance.TestAccSDKv2Provider.Meta().(*helper.ProviderMeta).Client

		if instance == nil || instance.ID == 0 {
			return fmt.Errorf("Error fetching disks: invalid Instance argument")
		}

		instanceDisks, err := client.ListInstanceDisks(context.Background(), instance.ID, nil)
		if err != nil {
			return fmt.Errorf("Error fetching disks: %s", err)
		}

		if len(instanceDisks) == 0 {
			return fmt.Errorf("No disks")
		}

		for _, tests := range disksTests {
			if err := tests(instanceDisks); err != nil {
				return err
			}
		}

		return nil
	}
}

type (
	testConfigFunc  func(config linodego.InstanceConfig) error
	testConfigsFunc func(config []linodego.InstanceConfig) error
)

// testConfig verifies a labeled config exists and runs many tests against that config
func testConfig(label string, configTests ...testConfigFunc) testConfigsFunc {
	return func(configs []linodego.InstanceConfig) error {
		for _, config := range configs {
			if config.Label == label {
				for _, test := range configTests {
					if err := test(config); err != nil {
						return err
					}
				}
				return nil
			}
		}
		return fmt.Errorf("should have found Instance config with label: %s", label)
	}
}

func testConfigExists(configPtr *linodego.InstanceConfig) testConfigFunc {
	return func(config linodego.InstanceConfig) error {
		*configPtr = config
		return nil
	}
}

func testConfigLabel(label string) testConfigFunc {
	return func(config linodego.InstanceConfig) error {
		if config.Label != label {
			return fmt.Errorf("should have matching labels: %s != %s", config.Label, label)
		}
		return nil
	}
}

func testConfigKernel(kernel string) testConfigFunc {
	return func(config linodego.InstanceConfig) error {
		if config.Kernel != kernel {
			return fmt.Errorf("should have matching kernels: %s != %s", config.Kernel, kernel)
		}
		return nil
	}
}

func testConfigComments(comments string) testConfigFunc {
	return func(config linodego.InstanceConfig) error {
		if config.Comments != comments {
			return fmt.Errorf("should have matching comments: %s != %s", config.Comments, comments)
		}
		return nil
	}
}

func testConfigSDADisk(disk *linodego.InstanceDisk) testConfigFunc {
	return func(config linodego.InstanceConfig) error {
		if disk == nil || config.Devices == nil || config.Devices.SDA == nil || config.Devices.SDA.DiskID != disk.ID {
			return fmt.Errorf("should have SDA with expected disk id")
		}
		return nil
	}
}

func testConfigSDBDisk(disk *linodego.InstanceDisk) testConfigFunc {
	return func(config linodego.InstanceConfig) error {
		if disk == nil || config.Devices == nil || config.Devices.SDB == nil || config.Devices.SDB.DiskID != disk.ID {
			return fmt.Errorf("should have SDB with expected disk id")
		}
		return nil
	}
}

func testConfigSDBVolume(volume *linodego.Volume) testConfigFunc {
	return func(config linodego.InstanceConfig) error {
		if volume == nil || config.Devices == nil || config.Devices.SDB == nil || config.Devices.SDB.VolumeID != volume.ID {
			return fmt.Errorf("should have SDB with expected volume id")
		}
		return nil
	}
}

func instanceDiskID(disk *linodego.InstanceDisk) string {
	return strconv.Itoa(disk.ID)
}

// checkComputeInstanceConfigs verifies any configs exist and runs config specific tests against a target instance
func checkComputeInstanceConfigs(instance *linodego.Instance, configsTests ...testConfigsFunc) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := acceptance.TestAccSDKv2Provider.Meta().(*helper.ProviderMeta).Client

		if instance == nil || instance.ID == 0 {
			return fmt.Errorf("Error fetching configs: invalid Instance argument")
		}

		instanceConfigs, err := client.ListInstanceConfigs(context.Background(), instance.ID, nil)
		if err != nil {
			return fmt.Errorf("Error fetching configs: %s", err)
		}

		if len(instanceConfigs) == 0 {
			return fmt.Errorf("No configs")
		}

		for _, tests := range configsTests {
			if err := tests(instanceConfigs); err != nil {
				return err
			}
		}

		return nil
	}
}

func checkInstanceDiskExists(instance *linodego.Instance, label string, instanceDisk *linodego.InstanceDisk) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := acceptance.TestAccSDKv2Provider.Meta().(*helper.ProviderMeta).Client

		if instance == nil || instance.ID == 0 {
			return fmt.Errorf("Error fetching disks: invalid Instance argument")
		}

		instanceDisks, err := client.ListInstanceDisks(context.Background(), instance.ID, nil)
		if err != nil {
			return fmt.Errorf("Error fetching disks: %s", err)
		}

		if len(instanceDisks) == 0 {
			return fmt.Errorf("No disks")
		}

		for _, disk := range instanceDisks {
			if disk.Label == label {
				*instanceDisk = disk
				return nil
			}
		}

		return fmt.Errorf("Disk not found: %s", label)
	}
}

func checkComputeInstanceDisk(instance *linodego.Instance, label string, size int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := acceptance.TestAccSDKv2Provider.Meta().(*helper.ProviderMeta).Client

		if instance == nil || instance.ID == 0 {
			return fmt.Errorf("Error fetching disks: invalid Instance argument")
		}

		instanceDisks, err := client.ListInstanceDisks(context.Background(), instance.ID, nil)
		if err != nil {
			return fmt.Errorf("Error fetching disks: %s", err)
		}

		if len(instanceDisks) == 0 {
			return fmt.Errorf("No disks")
		}

		for _, disk := range instanceDisks {
			if disk.Label == label && disk.Size == size {
				return nil
			}
		}

		return fmt.Errorf("Disk not found: %s", label)
	}
}

func TestAccResourceInstance_withReservedIP(t *testing.T) {
	t.Parallel()

	var instance linodego.Instance
	resourceName := "linode_instance.foobar"
	instanceName := acctest.RandomWithPrefix("tf_test")
	rootPass := acctest.RandString(16)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.WithReservedIP(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resourceName, &instance),
					resource.TestCheckResourceAttr(resourceName, "label", instanceName),
					resource.TestCheckResourceAttr(resourceName, "ipv4.#", "1"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"root_pass", "authorized_keys", "image", "migration_type", "resize_disk", "firewall_id"},
			},
		},
	})
}

func TestAccResourceInstance_deleteWithReservedIP(t *testing.T) {
	t.Parallel()
	var instance linodego.Instance
	resourceName := "linode_instance.foobar"
	reservedIP := ""
	instanceName := acctest.RandomWithPrefix("tf_test")
	ipResourceName := "linode_networking_ip.test"
	rootPass := acctest.RandString(16)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.WithReservedIP(t, instanceName, acceptance.PublicKeyMaterial, testRegion, rootPass),
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resourceName, &instance),
					resource.TestCheckResourceAttr(resourceName, "label", instanceName),
					resource.TestCheckResourceAttr(resourceName, "ipv4.#", "1"),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources[ipResourceName]
						if !ok {
							return fmt.Errorf("Not found: %s", ipResourceName)
						}
						reservedIP = rs.Primary.Attributes["address"]
						return nil
					},
				),
			},
			{
				Config: tmpl.OnlyReservedIP(t, testRegion), // This config only includes the reserved IP resource
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						client := acceptance.TestAccSDKv2Provider.Meta().(*helper.ProviderMeta).Client

						// Check if the instance is deleted
						_, err := client.GetInstance(context.Background(), instance.ID)
						if err == nil {
							return fmt.Errorf("Linode instance %d still exists", instance.ID)
						}
						if apiErr, ok := err.(*linodego.Error); ok && apiErr.Code != 404 {
							return fmt.Errorf("Error requesting Linode instance %d: %s", instance.ID, err)
						}

						// Check if the Reserved IP still exists and is reserved
						ip, err := client.GetIPAddress(context.Background(), reservedIP)
						if err != nil {
							return fmt.Errorf("Error checking if Reserved IP exists: %s", err)
						}
						if !ip.Reserved {
							return fmt.Errorf("Reserved IP %s is no longer reserved after instance deletion", reservedIP)
						}

						return nil
					},
				),
			},
		},
	})
}

func TestAccResourceInstance_withLock(t *testing.T) {
	var instance linodego.Instance
	label := acctest.RandomWithPrefix("tf_test")
	lockType := "cannot_delete"
	resName := "linode_instance.my-inst"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.WithLock(t, label, testRegion, lockType),
			},
			{
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					acceptance.CheckInstanceExists(resName, &instance),
					resource.TestCheckResourceAttr(resName, "label", label),
					resource.TestCheckResourceAttr(resName, "locks.#", "1"),
					resource.TestCheckTypeSetElemAttr(resName, "locks.*", lockType),
				),
			},
		},
	})
}

func TestAccResourceInstance_linodeInterfacesRDMAVPC(t *testing.T) {
	t.Parallel()

	// The RDMA plan reports as unavailable in every region. To reduce race conditions,
	// we require to set a region that supports RDMA via an environment variable.
	rdmaRegion := os.Getenv("LINODE_RDMA_REGION")
	if rdmaRegion == "" {
		t.Skip("LINODE_RDMA_REGION must be set to run this test")
	}

	resName := "linode_instance.foobar"
	ifaceResName := "linode_interface.foobar_iface"
	instanceName := acctest.RandomWithPrefix("tf-test")
	rootPass := acctest.RandString(64)
	updatedIPv4 := "10.0.1.5"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckInstanceDestroy,

		Steps: []resource.TestStep{
			{
				Config: tmpl.LinodeInterfacesRDMAVPC(t, instanceName, rdmaRegion, rootPass),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("label"),
						knownvalue.StringExact(instanceName),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("region"),
						knownvalue.StringExact(rdmaRegion),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("interface_generation"),
						knownvalue.StringExact("linode"),
					),
					// Eight RDMA VPC interfaces plus one regular VPC interface.
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("linode_interfaces"),
						knownvalue.ListSizeExact(9),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("linode_interfaces").
							AtSliceIndex(0).
							AtMapKey("rdma_vpc").
							AtSliceIndex(0).
							AtMapKey("ipv4").
							AtSliceIndex(0).
							AtMapKey("addresses").
							AtSliceIndex(0).
							AtMapKey("address"),
						knownvalue.StringExact("auto"),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("linode_interfaces").
							AtSliceIndex(0).
							AtMapKey("rdma_vpc").
							AtSliceIndex(0).
							AtMapKey("ipv4").
							AtSliceIndex(0).
							AtMapKey("addresses").
							AtSliceIndex(0).
							AtMapKey("primary"),
						knownvalue.Bool(true),
					),
					// All eight RDMA interfaces share the same RDMA subnet.
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("linode_interfaces").
							AtSliceIndex(7).
							AtMapKey("rdma_vpc").
							AtSliceIndex(0).
							AtMapKey("subnet_id"),
						knownvalue.NotNull(),
					),
					// The trailing interface is a regular VPC interface.
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("linode_interfaces").
							AtSliceIndex(8).
							AtMapKey("vpc").
							AtSliceIndex(0).
							AtMapKey("subnet_id"),
						knownvalue.NotNull(),
					),
				},
			},
			// Import one of the instance's existing RDMA VPC interfaces into a
			// linode_interface resource. RDMA VPC interfaces cannot be created via
			// the linode_interface resource, so it is imported (and persisted) rather
			// than applied.
			{
				Config:             tmpl.LinodeInterfacesRDMAVPCManage(t, instanceName, rdmaRegion, rootPass),
				ResourceName:       ifaceResName,
				ImportState:        true,
				ImportStatePersist: true,
				ImportStateIdFunc:  rdmaVPCImportStateID,
			},
			// Update the managed RDMA VPC interface: move it to a second RDMA subnet
			// and assign a specific primary IPv4 address.
			{
				Config: tmpl.LinodeInterfacesRDMAVPCManageUpdated(t, instanceName, rdmaRegion, rootPass, updatedIPv4),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(ifaceResName, tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(ifaceResName, tfjsonpath.New("linode_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(ifaceResName, tfjsonpath.New("rdma_vpc").AtMapKey("vpc_id"), knownvalue.NotNull()),
					// The interface now points at the second RDMA subnet.
					statecheck.CompareValuePairs(
						ifaceResName,
						tfjsonpath.New("rdma_vpc").AtMapKey("subnet_id"),
						"linode_vpc_subnet.rdma2",
						tfjsonpath.New("id"),
						helper.TypeAgnosticComparer(),
					),
					statecheck.ExpectKnownValue(
						ifaceResName,
						tfjsonpath.New("rdma_vpc").AtMapKey("ipv4").AtMapKey("addresses"),
						knownvalue.ListSizeExact(1),
					),
					statecheck.ExpectKnownValue(
						ifaceResName,
						tfjsonpath.New("rdma_vpc").AtMapKey("ipv4").AtMapKey("addresses").AtSliceIndex(0).AtMapKey("address"),
						knownvalue.StringExact(updatedIPv4),
					),
					statecheck.ExpectKnownValue(
						ifaceResName,
						tfjsonpath.New("rdma_vpc").AtMapKey("ipv4").AtMapKey("addresses").AtSliceIndex(0).AtMapKey("primary"),
						knownvalue.Bool(true),
					),
				},
			},
			// Update the managed RDMA VPC interface's IPv4 address to "auto".
			// The API-resolved IP is written to state (not the literal "auto"),
			// and the "auto" custom type's semantic equality keeps the plan empty
			// on the following refresh (no perpetual diff).
			{
				Config: tmpl.LinodeInterfacesRDMAVPCManageUpdated(t, instanceName, rdmaRegion, rootPass, "auto"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						ifaceResName,
						tfjsonpath.New("rdma_vpc").AtMapKey("ipv4").AtMapKey("addresses"),
						knownvalue.ListSizeExact(1),
					),
					statecheck.ExpectKnownValue(
						ifaceResName,
						tfjsonpath.New("rdma_vpc").AtMapKey("ipv4").AtMapKey("addresses").AtSliceIndex(0).AtMapKey("address"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						ifaceResName,
						tfjsonpath.New("rdma_vpc").AtMapKey("ipv4").AtMapKey("addresses").AtSliceIndex(0).AtMapKey("primary"),
						knownvalue.Bool(true),
					),
				},
			},
		},
	})
}

func rdmaVPCImportStateID(s *terraform.State) (string, error) {
	client := acceptance.TestAccSDKv2Provider.Meta().(*helper.ProviderMeta).Client

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "linode_instance" {
			continue
		}

		linodeID, err := strconv.Atoi(rs.Primary.ID)
		if err != nil {
			return "", fmt.Errorf("Error parsing Linode ID %v to int: %s", rs.Primary.ID, err)
		}

		interfaces, err := client.ListInterfaces(context.Background(), linodeID, nil)
		if err != nil {
			return "", fmt.Errorf("Error listing interfaces for instance %d: %s", linodeID, err)
		}

		for _, iface := range interfaces {
			if iface.RDMAVPC != nil {
				return fmt.Sprintf("%d,%d", linodeID, iface.ID), nil
			}
		}
		return "", fmt.Errorf("no RDMA VPC interface found for instance %d", linodeID)
	}

	return "", fmt.Errorf("no linode_instance found in state")
}
