//go:build integration || databasevalkeyv2

package databasevalkeyv2_test

import (
	"context"
	"fmt"
	"log"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/hashicorp/go-version"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/linode/linodego/v2"
	"github.com/linode/terraform-provider-linode/v4/linode/acceptance"
	"github.com/linode/terraform-provider-linode/v4/linode/databasevalkeyv2/tmpl"
	"github.com/linode/terraform-provider-linode/v4/linode/helper/databaseshared"
)

var (
	testRegion, testVPCRegion, testEngine string
	valkeyAvailabilityError               error
	valkeyVPCAvailabilityError            error
)

func init() {
	resource.AddTestSweepers("linode_database_valkey_v2", &resource.Sweeper{
		Name: "linode_database_valkey_v2",
		F:    sweep,
	})

	client, err := acceptance.GetTestClient()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	region, err := acceptance.NewRegionSelector(ctx, client).
		WithCapabilities(linodego.CapabilityDBAAS).
		WithSiteType("core").
		Random()
	if err != nil {
		valkeyAvailabilityError = err
		return
	}
	testRegion = region

	vpcRegion, err := acceptance.NewRegionSelector(ctx, client).
		WithCapabilities(linodego.CapabilityDBAAS, linodego.CapabilityVPCs).
		WithSiteType("core").
		Random()
	if err != nil {
		valkeyVPCAvailabilityError = err
	} else {
		testVPCRegion = vpcRegion
	}

	engine, err := databaseshared.ResolveValidDBEngine(context.Background(), *client, string(linodego.DatabaseEngineTypeValkey))
	if err != nil {
		valkeyAvailabilityError = err
		return
	}
	testEngine = engine.ID
}

func valkeyPreCheck(t *testing.T) {
	acceptance.PreCheck(t)
	if valkeyAvailabilityError != nil {
		t.Fatalf("failed to initialize Valkey acceptance tests: %v", valkeyAvailabilityError)
	}
}

func valkeyVPCPreCheck(t *testing.T) {
	valkeyPreCheck(t)
	if valkeyVPCAvailabilityError != nil {
		t.Skipf("Valkey VPC is not available in this test account: %v", valkeyVPCAvailabilityError)
	}
}

func sweep(prefix string) error {
	client, err := acceptance.GetTestClient()
	if err != nil {
		return fmt.Errorf("failed to get client: %w", err)
	}

	databases, err := client.ListValkeyDatabases(context.Background(), acceptance.SweeperListOptions(prefix, "label"))
	if err != nil {
		return fmt.Errorf("failed to list Valkey databases: %w", err)
	}
	for _, database := range databases {
		if !acceptance.ShouldSweep(prefix, database.Label) {
			continue
		}
		if err := client.DeleteValkeyDatabase(context.Background(), database.ID); err != nil {
			return fmt.Errorf("failed to delete Valkey database %s during sweep: %w", database.Label, err)
		}
	}
	return nil
}

func waitForValkeySnapshot(t *testing.T, label string) {
	t.Helper()

	client, err := acceptance.GetTestClient()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		databases, err := client.ListValkeyDatabases(ctx, &linodego.ListOptions{})
		if err != nil {
			t.Fatalf("failed to list Valkey databases while waiting for snapshots: %v", err)
		}
		for _, database := range databases {
			if database.Label == label && len(database.AvailableRestoreTimes) > 0 {
				return
			}
		}

		select {
		case <-ticker.C:
		case <-ctx.Done():
			t.Fatalf("timed out waiting for Valkey database %q to expose a restore snapshot", label)
			return
		}
	}
}

func deleteValkeyDatabaseAndWait(t *testing.T, databaseID int) {
	t.Helper()

	client, err := acceptance.GetTestClient()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	if err := client.DeleteValkeyDatabase(ctx, databaseID); err != nil {
		t.Fatalf("failed to delete Valkey database %d: %v", databaseID, err)
	}

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		_, err := client.GetValkeyDatabase(ctx, databaseID)
		if linodego.IsNotFound(err) {
			return
		}
		if err != nil {
			t.Fatalf("failed to verify deletion of Valkey database %d: %v", databaseID, err)
		}
		select {
		case <-ticker.C:
		case <-ctx.Done():
			t.Fatalf("timed out waiting for Valkey database %d to be deleted", databaseID)
			return
		}
	}
}

func TestAccResourceDatabaseValkeyV2_basic(t *testing.T) {
	t.Parallel()

	const resourceName = "linode_database_valkey_v2.foobar"
	label := acctest.RandomWithPrefix("tf_test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { valkeyPreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckValkeyDatabaseV2Destroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.Basic(t, label, testRegion, testEngine),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("label"), knownvalue.StringExact(label)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine_id"), knownvalue.StringExact(testEngine)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("status"), knownvalue.StringExact("active")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("version"), knownvalue.NotNull()),
				},
			},
			{
				Config:   tmpl.Basic(t, label, testRegion, testEngine),
				PlanOnly: true,
			},
			{
				Config: tmpl.Basic(t, label+"-updated", testRegion, testEngine),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("created"), knownvalue.NotNull()),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("encrypted"), knownvalue.NotNull()),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine"), knownvalue.StringExact("valkey")),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("platform"), knownvalue.NotNull()),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("port"), knownvalue.NotNull()),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("label"), knownvalue.StringExact(label+"-updated")),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"updated", "members", "available_restore_times", "version"},
			},
		},
	})
}

func TestAccResourceDatabaseValkeyV2_externalDeletion(t *testing.T) {
	t.Parallel()

	const resourceName = "linode_database_valkey_v2.foobar"
	label := acctest.RandomWithPrefix("tf_test")
	databaseID := 0

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { valkeyPreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckValkeyDatabaseV2Destroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.Basic(t, label, testRegion, testEngine),
				Check: func(state *terraform.State) error {
					resourceState := state.RootModule().Resources[resourceName]
					id, err := strconv.Atoi(resourceState.Primary.ID)
					if err != nil {
						return fmt.Errorf("failed to parse Valkey database ID %q: %w", resourceState.Primary.ID, err)
					}
					databaseID = id
					return nil
				},
			},
			{
				PreConfig:          func() { deleteValkeyDatabaseAndWait(t, databaseID) },
				Config:             tmpl.Basic(t, label, testRegion, testEngine),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestAccResourceDatabaseValkeyV2_complex(t *testing.T) {
	t.Parallel()

	const resourceName = "linode_database_valkey_v2.foobar"
	label := acctest.RandomWithPrefix("tf_test")
	updates := tmpl.TemplateData{
		Label: label, Region: testRegion, EngineID: testEngine, Type: "g7-dedicated-4-2",
		AllowedIP: "10.0.0.3/32", ClusterSize: 1,
		Updates: tmpl.TemplateDataUpdates{HourOfDay: 3, DayOfWeek: 2, Duration: 4, Frequency: "weekly"},
	}
	resized := updates
	resized.AllowedIP = "10.0.0.4/32"
	resized.ClusterSize = 3
	cleared := resized
	cleared.AllowedIP = ""
	maintenanceOnly := cleared
	maintenanceOnly.Updates.HourOfDay = 4

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { valkeyPreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckValkeyDatabaseV2Destroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.Complex(t, updates),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resourceName,
						tfjsonpath.New("allow_list"),
						knownvalue.SetExact([]knownvalue.Check{knownvalue.StringExact("10.0.0.3/32")}),
					),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cluster_size"), knownvalue.Int64Exact(1)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("status"), knownvalue.StringExact("active")),
				},
			},
			{
				Config: tmpl.Complex(t, resized),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resourceName,
						tfjsonpath.New("allow_list"),
						knownvalue.SetExact([]knownvalue.Check{knownvalue.StringExact("10.0.0.4/32")}),
					),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cluster_size"), knownvalue.Int64Exact(3)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("status"), knownvalue.StringExact("active")),
				},
			},
			{
				Config: tmpl.Complex(t, cleared),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("allow_list"), knownvalue.SetExact([]knownvalue.Check{})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cluster_size"), knownvalue.Int64Exact(3)),
				},
			},
			{
				Config: tmpl.Complex(t, maintenanceOnly),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("allow_list"), knownvalue.SetExact([]knownvalue.Check{})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("updates").AtMapKey("hour_of_day"), knownvalue.Int64Exact(4)),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"updated", "members", "available_restore_times", "version"},
			},
		},
	})
}

func TestAccResourceDatabaseValkeyV2_resize(t *testing.T) {
	t.Parallel()
	valkeyPreCheck(t)
	client, err := acceptance.GetTestClient()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	sourceType, err := client.GetDatabaseType(ctx, nil, "g7-dedicated-4-2")
	if err != nil {
		t.Fatal(err)
	}
	planTypes, err := client.ListDatabaseTypes(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	var targetType *linodego.DatabaseType
	for _, planType := range planTypes {
		if planType.Deprecated || planType.Class != sourceType.Class || planType.Memory <= sourceType.Memory {
			continue
		}
		for _, cluster := range planType.Engines.Valkey {
			if cluster.Quantity == 3 && (targetType == nil || planType.Memory < targetType.Memory) {
				targetType = &planType
			}
		}
	}
	if targetType == nil {
		t.Skip("the catalog does not offer a larger same-class plan for a three-node Valkey cluster")
	}

	const resourceName = "linode_database_valkey_v2.foobar"
	label := acctest.RandomWithPrefix("tf_test")
	var databaseID string

	initial := tmpl.TemplateData{
		Label: label, Region: testRegion, EngineID: testEngine, Type: "g7-dedicated-4-2",
		AllowedIP: "10.0.0.3/32", ClusterSize: 1,
		Updates: tmpl.TemplateDataUpdates{HourOfDay: 3, DayOfWeek: 2, Duration: 4, Frequency: "weekly"},
	}
	clusterResized := initial
	clusterResized.ClusterSize = 3
	planResized := clusterResized
	planResized.Type = targetType.ID

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { valkeyPreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckValkeyDatabaseV2Destroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.Complex(t, initial),
				Check: func(state *terraform.State) error {
					databaseID = state.RootModule().Resources[resourceName].Primary.ID
					return nil
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cluster_size"), knownvalue.Int64Exact(1)),
				},
			},
			{
				Config: tmpl.Complex(t, clusterResized),
				Check: func(state *terraform.State) error {
					if state.RootModule().Resources[resourceName].Primary.ID != databaseID {
						return fmt.Errorf("cluster-size resize replaced the database")
					}
					return nil
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cluster_size"), knownvalue.Int64Exact(3)),
				},
			},
			{
				Config: tmpl.Complex(t, planResized),
				Check: func(state *terraform.State) error {
					if state.RootModule().Resources[resourceName].Primary.ID != databaseID {
						return fmt.Errorf("plan-type resize replaced the database")
					}
					return nil
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("type"), knownvalue.StringExact(targetType.ID)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cluster_size"), knownvalue.Int64Exact(3)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("status"), knownvalue.StringExact("active")),
				},
			},
		},
	})
}

func TestAccResourceDatabaseValkeyV2_engineVersion(t *testing.T) {
	t.Parallel()
	valkeyPreCheck(t)
	client, err := acceptance.GetTestClient()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	engines, err := client.ListDatabaseEngines(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	var candidates []linodego.DatabaseEngine
	versions := make(map[string]*version.Version)
	for _, engine := range engines {
		if engine.Engine != "valkey" {
			continue
		}
		_, catalogVersion, err := databaseshared.ParseDatabaseEngineSlug(engine.ID)
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := version.NewVersion(catalogVersion)
		if err != nil {
			t.Fatal(err)
		}
		versions[engine.ID] = parsed
		candidates = append(candidates, engine)
	}
	slices.SortFunc(candidates, func(first, second linodego.DatabaseEngine) int {
		return versions[first.ID].Compare(versions[second.ID])
	})
	var sourceEngine, targetEngine string
	for index := 1; index < len(candidates); index++ {
		previous, current := candidates[index-1], candidates[index]
		previousVersion, currentVersion := versions[previous.ID], versions[current.ID]
		if previousVersion.Segments()[0] == currentVersion.Segments()[0] && previousVersion.LessThan(currentVersion) {
			sourceEngine, targetEngine = previous.ID, current.ID
			break
		}
	}
	if targetEngine == "" {
		t.Skip("the catalog does not offer two Valkey versions within the same major release")
	}
	const resourceName = "linode_database_valkey_v2.foobar"
	label := acctest.RandomWithPrefix("tf_test")
	var databaseID string
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { valkeyPreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckValkeyDatabaseV2Destroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.Basic(t, label, testRegion, sourceEngine),
				Check: func(state *terraform.State) error {
					databaseID = state.RootModule().Resources[resourceName].Primary.ID
					return nil
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine_id"), knownvalue.StringExact(sourceEngine)),
				},
			},
			{
				Config: tmpl.Basic(t, label, testRegion, targetEngine),
				Check: func(state *terraform.State) error {
					if state.RootModule().Resources[resourceName].Primary.ID != databaseID {
						return fmt.Errorf("engine version upgrade replaced the database")
					}
					return nil
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine_id"), knownvalue.StringExact(targetEngine)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("status"), knownvalue.StringExact("active")),
				},
			},
			{
				Config:   tmpl.Basic(t, label, testRegion, targetEngine),
				PlanOnly: true,
			},
		},
	})
}

func TestAccResourceDatabaseValkeyV2_fork(t *testing.T) {
	t.Parallel()

	const sourceName = "linode_database_valkey_v2.foobar"
	const forkName = "linode_database_valkey_v2.fork"
	const latestForkName = "linode_database_valkey_v2.fork_latest"
	label := acctest.RandomWithPrefix("tf_test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { valkeyPreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckValkeyDatabaseV2Destroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.Basic(t, label, testRegion, testEngine),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(sourceName, tfjsonpath.New("status"), knownvalue.StringExact("active")),
				},
			},
			{
				PreConfig: func() { waitForValkeySnapshot(t, label) },
				Config:    tmpl.Fork(t, label, testRegion, testEngine, "g7-dedicated-4-2"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(sourceName, tfjsonpath.New("available_restore_times"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(forkName, tfjsonpath.New("fork_source"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(forkName, tfjsonpath.New("fork_restore_time"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(forkName, tfjsonpath.New("status"), knownvalue.StringExact("active")),
					statecheck.ExpectKnownValue(latestForkName, tfjsonpath.New("fork_source"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(latestForkName, tfjsonpath.New("fork_restore_time"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(latestForkName, tfjsonpath.New("status"), knownvalue.StringExact("active")),
				},
			},
			{
				ResourceName:            forkName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"updated", "members", "available_restore_times", "version"},
			},
		},
	})
}

func TestAccResourceDatabaseValkeyV2_suspension(t *testing.T) {
	t.Parallel()

	const resourceName = "linode_database_valkey_v2.foobar"
	label := acctest.RandomWithPrefix("tf_test")
	data := tmpl.TemplateData{Label: label, Region: testRegion, EngineID: testEngine, Type: "g7-dedicated-4-2", Suspended: true}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { valkeyPreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckValkeyDatabaseV2Destroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.Suspension(t, data),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("status"), knownvalue.StringExact("suspended")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("suspended"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("root_password"), knownvalue.Null()),
				},
			},
			{
				Config: tmpl.Suspension(t, func() tmpl.TemplateData { data.Suspended = false; return data }()),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("status"), knownvalue.StringExact("active")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("suspended"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("root_password"), knownvalue.NotNull()),
				},
			},
			{
				Config: tmpl.Suspension(t, func() tmpl.TemplateData { data.Suspended = true; return data }()),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("status"), knownvalue.StringExact("suspended")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("suspended"), knownvalue.Bool(true)),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"updated", "members", "available_restore_times", "version", "ca_cert", "root_password", "root_username"},
			},
		},
	})
}

func TestAccResourceDatabaseValkeyV2_engineConfig(t *testing.T) {
	t.Parallel()

	const resourceName = "linode_database_valkey_v2.foobar"
	label := acctest.RandomWithPrefix("tf_test")
	data := tmpl.TemplateDataEngineConfig{
		Label: label, Region: testRegion, EngineID: testEngine, Type: "g7-dedicated-4-2",
		EngineConfigBackupHour: 1, EngineConfigBackupMinute: 15, EngineConfigFrequentSnapshots: true,
		EngineConfigValkeyACLChannelsDefault: "allchannels", EngineConfigValkeyActiveExpireEffort: 2,
		EngineConfigValkeyActiveDefrag: true, EngineConfigValkeyLFUDecayTime: 1, EngineConfigValkeyLFULogFactor: 10,
		EngineConfigValkeyMaxmemoryPolicy: "allkeys-lru", EngineConfigValkeyNumberOfDatabases: 16,
		EngineConfigValkeyPersistence: "rdb", EngineConfigValkeyPubsubClientOutputBufferLimit: 32768,
		EngineConfigValkeyTimeout: 300,
	}
	updated := data
	updated.EngineConfigBackupHour = 2
	updated.EngineConfigBackupMinute = 30
	updated.EngineConfigFrequentSnapshots = false
	updated.EngineConfigValkeyACLChannelsDefault = "resetchannels"
	updated.EngineConfigValkeyActiveExpireEffort = 4
	updated.EngineConfigValkeyActiveDefrag = false
	updated.EngineConfigValkeyLFUDecayTime = 2
	updated.EngineConfigValkeyLFULogFactor = 20
	updated.EngineConfigValkeyTimeout = 600
	updated.EngineConfigValkeyMaxmemoryPolicy = "volatile-lru"
	updated.EngineConfigValkeyNumberOfDatabases = 32
	updated.EngineConfigValkeyPubsubClientOutputBufferLimit = 65536

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { valkeyPreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckValkeyDatabaseV2Destroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.EngineConfig(t, data),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine_config_backup_hour"), knownvalue.Int64Exact(1)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine_config_backup_minute"), knownvalue.Int64Exact(15)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine_config_frequent_snapshots"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(
						resourceName,
						tfjsonpath.New("engine_config_valkey_acl_channels_default"),
						knownvalue.StringExact("allchannels"),
					),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine_config_valkey_active_expire_effort"), knownvalue.Int64Exact(2)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine_config_valkey_activedefrag"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine_config_valkey_lfu_decay_time"), knownvalue.Int64Exact(1)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine_config_valkey_lfu_log_factor"), knownvalue.Int64Exact(10)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine_config_valkey_timeout"), knownvalue.Int64Exact(300)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine_config_valkey_maxmemory_policy"), knownvalue.StringExact("allkeys-lru")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine_config_valkey_number_of_databases"), knownvalue.Int64Exact(16)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine_config_valkey_persistence"), knownvalue.StringExact("rdb")),
					statecheck.ExpectKnownValue(
						resourceName,
						tfjsonpath.New("engine_config_valkey_pubsub_client_output_buffer_limit"),
						knownvalue.Int64Exact(32768),
					),
				},
			},
			{
				Config: tmpl.EngineConfig(t, updated),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine_config_backup_hour"), knownvalue.Int64Exact(2)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine_config_backup_minute"), knownvalue.Int64Exact(30)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine_config_frequent_snapshots"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(
						resourceName,
						tfjsonpath.New("engine_config_valkey_acl_channels_default"),
						knownvalue.StringExact("resetchannels"),
					),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine_config_valkey_active_expire_effort"), knownvalue.Int64Exact(4)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine_config_valkey_activedefrag"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine_config_valkey_lfu_decay_time"), knownvalue.Int64Exact(2)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine_config_valkey_lfu_log_factor"), knownvalue.Int64Exact(20)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine_config_valkey_timeout"), knownvalue.Int64Exact(600)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine_config_valkey_maxmemory_policy"), knownvalue.StringExact("volatile-lru")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine_config_valkey_number_of_databases"), knownvalue.Int64Exact(32)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("engine_config_valkey_persistence"), knownvalue.StringExact("rdb")),
					statecheck.ExpectKnownValue(
						resourceName,
						tfjsonpath.New("engine_config_valkey_pubsub_client_output_buffer_limit"),
						knownvalue.Int64Exact(65536),
					),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"updated", "members", "available_restore_times", "version"},
			},
		},
	})
}

func TestAccResourceDatabaseValkeyV2_vpc(t *testing.T) {
	t.Parallel()

	const resourceName = "linode_database_valkey_v2.foobar"
	label := acctest.RandomWithPrefix("tf_test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { valkeyVPCPreCheck(t) },
		ProtoV6ProviderFactories: acceptance.ProtoV6ProviderFactories,
		CheckDestroy:             acceptance.CheckValkeyDatabaseV2Destroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.VPC0(t, label, testVPCRegion, testEngine, "g7-dedicated-4-2"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("private_network").AtMapKey("public_access"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("private_network").AtMapKey("vpc_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("private_network").AtMapKey("subnet_id"), knownvalue.NotNull()),
				},
			},
			{
				Config: tmpl.VPC1(t, label, testVPCRegion, testEngine, "g7-dedicated-4-2"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("private_network").AtMapKey("public_access"), knownvalue.Bool(true)),
				},
			},
			{
				Config: tmpl.VPCDetach(t, label, testVPCRegion, testEngine, "g7-dedicated-4-2"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("private_network"), knownvalue.Null()),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"updated", "members", "available_restore_times", "version"},
			},
		},
	})
}

func TestAccResourceDatabaseValkeyV2_noPendingUpdatesRegression(t *testing.T) {
	t.Parallel()

	overriddenProvider := acceptance.NewFrameworkProviderWithClient(acceptance.NewClientWithDatabasePendingUpdates(t))
	const resourceName = "linode_database_valkey_v2.foobar"
	label := acctest.RandomWithPrefix("tf_test")

	resource.Test(t, resource.TestCase{
		PreCheck: func() { valkeyPreCheck(t) },
		ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){
			"linode": func() (tfprotov6.ProviderServer, error) {
				return acceptance.ProtoV6CustomProviderFactories["linode"](overriddenProvider, nil)
			},
		},
		CheckDestroy: acceptance.CheckValkeyDatabaseV2Destroy,
		Steps: []resource.TestStep{
			{
				Config: tmpl.Basic(t, label, testRegion, testEngine),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("pending_updates"), acceptance.DatabasePendingUpdatesSetExact),
				},
			},
			{
				Config: tmpl.Basic(t, label, testRegion, testEngine),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("pending_updates"), acceptance.DatabasePendingUpdatesSetExact),
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"updated", "members", "available_restore_times", "version"},
			},
		},
	})
}
