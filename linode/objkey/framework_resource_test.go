//go:build integration || objkey

package objkey_test

import (
	"context"
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/hashicorp/go-set/v3"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/linode/linodego/v3"
	"github.com/linode/terraform-provider-linode/v4/linode/acceptance"
	"github.com/linode/terraform-provider-linode/v4/linode/helper"
	"github.com/linode/terraform-provider-linode/v4/linode/objkey/tmpl"
	"github.com/stretchr/testify/require"
)

var testRegion string

func init() {
	resource.AddTestSweepers("linode_object_storage_key", &resource.Sweeper{
		Name: "linode_object_storage_key",
		F:    sweep,
	})

	endpoint, err := acceptance.GetRandomObjectStorageEndpoint()
	if err != nil {
		log.Fatal(err)
	}

	testRegion = acceptance.GetEndpointRegion(*endpoint)
}

func sweep(prefix string) error {
	client, err := acceptance.GetTestClient()
	if err != nil {
		return fmt.Errorf("Error getting client: %s", err)
	}

	objectStorageKeys, err := client.ListObjectStorageKeys(context.Background(), nil)
	if err != nil {
		return fmt.Errorf("Error getting object storage keys: %s", err)
	}
	for _, objectStorageKey := range objectStorageKeys {
		if !acceptance.ShouldSweep(prefix, objectStorageKey.Label) || !strings.HasPrefix(objectStorageKey.Label, prefix) {
			continue
		}
		err := client.DeleteObjectStorageKey(context.Background(), objectStorageKey.ID)
		if err != nil {
			return fmt.Errorf("Error destroying %s during sweep: %s", objectStorageKey.Label, err)
		}
	}

	return nil
}

func TestAccResourceObjectKey_basic(t *testing.T) {
	t.Parallel()

	resName := "linode_object_storage_key.foobar"
	objectStorageKeyLabel := acctest.RandomWithPrefix("tf_test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             checkObjectKeyDestroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.Basic(t, objectStorageKeyLabel),
				Check: resource.ComposeTestCheckFunc(
					checkObjectKeyExists,
					checkObjectKeySecretAccessible,
					resource.TestCheckResourceAttr(resName, "label", objectStorageKeyLabel),
					resource.TestCheckResourceAttrSet(resName, "access_key"),
					resource.TestCheckResourceAttrSet(resName, "secret_key"),
					resource.TestCheckResourceAttr(resName, "limited", "false"),
				),
			},
		},
	})
}

func TestAccResourceObjectKey_all_regions(t *testing.T) {
	t.Parallel()

	resName := "linode_object_storage_key.foobar"
	objectStorageKeyLabel := acctest.RandomWithPrefix("tf_test")
	client := acceptance.GetFrameworkTestClient(t, []helper.HTTPClientModifier{})

	endpoints, err := client.ListObjectStorageEndpoints(context.Background(), nil)
	require.NoError(t, err)

	allRegions := set.New[string](len(endpoints))
	classERegions := set.New[string](len(endpoints))
	keyClassesListed := false
	for _, endpoint := range endpoints {
		if endpoint.EndpointType != linodego.ObjectStorageEndpointIA0 {
			allRegions.Insert(endpoint.Region)
		}
		if len(endpoint.SupportedKeyClasses) > 0 {
			keyClassesListed = true
		}
		if slices.Contains(endpoint.SupportedKeyClasses, linodego.ObjectStorageKeyClassE) {
			classERegions.Insert(endpoint.Region)
		}
	}

	// The API lists key classes only for accounts with Infrequent Access enabled.
	regions := allRegions.Slice()
	if keyClassesListed {
		regions = classERegions.Slice()
	}
	require.NotEmpty(t, regions, "no object storage endpoint lists key class E")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             checkObjectKeyDestroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.AllRegions(t, objectStorageKeyLabel, regions),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("regions"),
						knownvalue.SetSizeExact(len(regions)),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("access_key"),
						knownvalue.NotNull(),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("secret_key"),
						knownvalue.NotNull(),
					),
				},
			},
		},
	})
}

func TestAccResourceObjectKey_limited(t *testing.T) {
	t.Parallel()

	resName := "linode_object_storage_key.foobar"
	objectStorageKeyLabel := acctest.RandomWithPrefix("tf-test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             checkObjectKeyDestroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.Limited(t, objectStorageKeyLabel, testRegion),
				Check: resource.ComposeTestCheckFunc(
					checkObjectKeyExists,
					checkObjectKeySecretAccessible,
					resource.TestCheckResourceAttr(resName, "label", fmt.Sprintf("%s_key", objectStorageKeyLabel)),
					resource.TestCheckResourceAttrSet(resName, "access_key"),
					resource.TestCheckResourceAttrSet(resName, "secret_key"),
					resource.TestCheckResourceAttr(resName, "limited", "true"),
					resource.TestCheckResourceAttr(resName, "bucket_access.#", "2"),
					resource.TestCheckResourceAttrSet(resName, "bucket_access.0.bucket_name"),
					resource.TestCheckResourceAttrSet(resName, "bucket_access.1.bucket_name"),
					resource.TestCheckResourceAttr(resName, "bucket_access.0.region", testRegion),
					resource.TestCheckResourceAttr(resName, "bucket_access.1.region", testRegion),
					resource.TestCheckResourceAttr(resName, "bucket_access.0.permissions", "read_only"),
					resource.TestCheckResourceAttr(resName, "bucket_access.1.permissions", "read_write"),
					resource.TestCheckResourceAttr(resName, "regions.#", "1"),
					resource.TestCheckResourceAttr(resName, "regions.0", testRegion),
				),
			},
		},
	})
}

func TestAccResourceObjectKey_update(t *testing.T) {
	t.Parallel()
	resName := "linode_object_storage_key.foobar"
	objectStorageKeyLabel := acctest.RandomWithPrefix("tf_test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             checkObjectKeyDestroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.Basic(t, objectStorageKeyLabel),
				Check: resource.ComposeTestCheckFunc(
					checkObjectKeyExists,
					checkObjectKeySecretAccessible,
					resource.TestCheckResourceAttr(resName, "label", objectStorageKeyLabel),
					resource.TestCheckResourceAttrSet(resName, "access_key"),
				),
			},
			{
				Config: tmpl.Updates(t, objectStorageKeyLabel),
				Check: resource.ComposeTestCheckFunc(
					checkObjectKeyExists,
					checkObjectKeySecretAccessible, // should be preserved in state
					resource.TestCheckResourceAttr(resName, "label", fmt.Sprintf("%s_renamed", objectStorageKeyLabel)),
					resource.TestCheckResourceAttrSet(resName, "access_key"),
				),
			},
		},
	})
}

func TestAccResourceObjectKey_iaExplicitClass(t *testing.T) {
	t.Parallel()

	testObjectKeyIA(t, iaEndpointOrSkip(t).Region, string(linodego.ObjectStorageKeyClassIA))
}

func TestAccResourceObjectKey_iaInferredClass(t *testing.T) {
	t.Parallel()

	testObjectKeyIA(t, iaEndpointOrSkip(t).Region, "")
}

// iaEndpointOrSkip skips t unless an IA0 endpoint lists key class IA. An account with the IA API
// flag off can still list IA0 endpoints, but its keys carry no key_class.
func iaEndpointOrSkip(t *testing.T) linodego.ObjectStorageEndpoint {
	t.Helper()

	endpoint := acceptance.GetRandomObjectStorageEndpointOrSkip(t, linodego.ObjectStorageEndpointIA0)
	if !slices.Contains(endpoint.SupportedKeyClasses, linodego.ObjectStorageKeyClassIA) {
		t.Skip("skipping: the IA0 endpoint does not list key class IA")
	}
	return endpoint
}

// testObjectKeyIA creates a key in an IA0 region, with keyClass left out of the config when empty.
func testObjectKeyIA(t *testing.T, region, keyClass string) {
	t.Helper()

	resName := "linode_object_storage_key.foobar"
	objectStorageKeyLabel := acctest.RandomWithPrefix("tf_test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acceptance.PreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             checkObjectKeyDestroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.IA(t, objectStorageKeyLabel, region, keyClass),
				Check: resource.ComposeTestCheckFunc(
					checkObjectKeyExists,
					checkObjectKeySecretAccessible,
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("label"),
						knownvalue.StringExact(objectStorageKeyLabel),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("key_class"),
						knownvalue.StringExact(string(linodego.ObjectStorageKeyClassIA)),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("limited"),
						knownvalue.Bool(false),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("regions"),
						knownvalue.SetExact([]knownvalue.Check{knownvalue.StringExact(region)}),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("regions_details"),
						knownvalue.SetExact([]knownvalue.Check{
							knownvalue.ObjectPartial(map[string]knownvalue.Check{
								"id":            knownvalue.StringExact(region),
								"endpoint_type": knownvalue.StringExact(string(linodego.ObjectStorageEndpointIA0)),
							}),
						}),
					),
					statecheck.ExpectKnownValue(
						resName,
						tfjsonpath.New("access_key"),
						knownvalue.NotNull(),
					),
				},
			},
		},
	})
}

func findObjectKeyResource(s *terraform.State) []*terraform.ResourceState {
	keys := []*terraform.ResourceState{}
	for _, res := range s.RootModule().Resources {
		if res.Type != "linode_object_storage_key" {
			continue
		}
		keys = append(keys, res)
	}
	return keys
}

func checkObjectKeySecretAccessible(s *terraform.State) error {
	keys := findObjectKeyResource(s)
	secret := keys[0].Primary.Attributes["secret_key"]

	if secret == "[REDACTED]" {
		return fmt.Errorf("Expected secret_key to be accessible but got '%s'", secret)
	}
	return nil
}

func checkObjectKeyExists(s *terraform.State) error {
	client := acceptance.TestAccSDKv2Provider.Meta().(*helper.ProviderMeta).Client

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "linode_object_storage_key" {
			continue
		}

		id, err := strconv.Atoi(rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("Error parsing %v to int", rs.Primary.ID)
		}

		_, err = client.GetObjectStorageKey(context.Background(), id)
		if err != nil {
			return fmt.Errorf("Error retrieving state of Object Storage Key %s: %s", rs.Primary.Attributes["label"], err)
		}
	}

	return nil
}

func checkObjectKeyDestroy(s *terraform.State) error {
	client := acceptance.TestAccSDKv2Provider.Meta().(*helper.ProviderMeta).Client
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "linode_object_storage_key" {
			continue
		}

		id, err := strconv.Atoi(rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("Error parsing %v to int", rs.Primary.ID)
		}
		if id == 0 {
			return fmt.Errorf("Would have considered %v as %d", rs.Primary.ID, id)
		}

		_, err = client.GetObjectStorageKey(context.Background(), id)

		if err == nil {
			return fmt.Errorf("Linode Object Storage Key with id %d still exists", id)
		}

		if apiErr, ok := err.(*linodego.Error); ok && apiErr.Code != 404 {
			return fmt.Errorf("Error requesting Linode Object Storage Key with id %d", id)
		}
	}

	return nil
}
