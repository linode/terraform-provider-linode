//go:build unit

package instancetypes_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/linode/linodego/v3"
	"github.com/linode/terraform-provider-linode/v4/linode"
	"github.com/stretchr/testify/assert"
)

func TestTerraformInstanceTypesRegion(t *testing.T) {
	price := &linodego.LinodePrice{Hourly: 0.1, Monthly: 50}
	addons := &linodego.LinodeAddons{Backups: &linodego.LinodeBackupsAddon{Price: price}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch req.URL.Path {
		case "/v4/linode/types":
			page, _ := strconv.Atoi(req.URL.Query().Get("page"))
			page = max(1, page)
			var data []linodego.LinodeType
			switch page {
			case 1:
				data = []linodego.LinodeType{
					{ID: "available", Label: "Linode available", Price: price, Addons: addons},
					{ID: "unavailable", Label: "Linode unavailable", Price: price, Addons: addons},
				}
			case 2:
				data = []linodego.LinodeType{
					{ID: "missing", Label: "Linode missing", Price: price, Addons: addons},
					{ID: "other", Label: "Other", Price: price, Addons: addons},
				}
			}
			assert.NoError(t, json.NewEncoder(w).Encode(map[string]any{
				"data": data, "page": page, "pages": 2, "results": 4,
			}))
		case "/v4/regions/us-east/availability":
			assert.NoError(t, json.NewEncoder(w).Encode([]linodego.RegionAvailability{
				{Region: "us-east", Plan: "available", Available: true},
				{Region: "us-east", Plan: "unavailable", Available: false},
				{Region: "us-east", Plan: "other", Available: true},
			}))
		case "/v4/regions/us-west/availability":
			assert.NoError(t, json.NewEncoder(w).Encode([]linodego.RegionAvailability{
				{Region: "us-west", Plan: "missing", Available: true},
			}))
		case "/v4/regions/us-empty/availability":
			assert.NoError(t, json.NewEncoder(w).Encode([]linodego.RegionAvailability{}))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"errors":[{"reason":"region not found"}]}`))
		}
	}))
	defer server.Close()

	configPath := filepath.Join(t.TempDir(), "linode-config")
	config := func(region, extra string) string {
		return fmt.Sprintf(`
provider "linode" {
  token                  = "test-token"
  url                    = %q
  api_version            = "v4"
  config_path            = %q
  disable_internal_cache = true
}
data "linode_instance_types" "test" {
  %s
  order = "asc"
  filter {
    name     = "label"
    values   = ["Linode"]
    match_by = "substring"
  }
}
%s
`, server.URL, configPath, region, extra)
	}
	factories := map[string]func() (tfprotov6.ProviderServer, error){
		"linode": providerserver.NewProtocol6WithError(linode.CreateFrameworkProvider("test")),
	}
	checks := func(ids ...string) []statecheck.StateCheck {
		values := make([]knownvalue.Check, len(ids))
		for i, id := range ids {
			values[i] = knownvalue.ObjectPartial(map[string]knownvalue.Check{
				"id": knownvalue.StringExact(id),
			})
		}
		return []statecheck.StateCheck{
			statecheck.ExpectKnownValue("data.linode_instance_types.test",
				tfjsonpath.New("types"), knownvalue.ListExact(values)),
		}
	}

	t.Run("state", func(t *testing.T) {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{
				{
					Config:            config("", ""),
					ConfigStateChecks: checks("available", "unavailable", "missing"),
				},
				{
					Config:            config(`region = "us-east"`, ""),
					ConfigStateChecks: checks("available"),
				},
				{
					Config:            config(`region = "us-west"`, ""),
					ConfigStateChecks: checks("missing"),
				},
				{
					Config:            config(`region = "us-empty"`, ""),
					ConfigStateChecks: checks(),
				},
			},
		})
	})

	t.Run("plan diagnostics", func(t *testing.T) {
		precondition := func(id string) string {
			return fmt.Sprintf(`
resource "terraform_data" "test" {
  lifecycle {
    precondition {
      condition     = contains([for t in data.linode_instance_types.test.types : t.id], %q)
      error_message = "Instance type is not available in this region."
    }
  }
}
`, id)
		}
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{
				{
					Config:             config(`region = "us-east"`, precondition("available")),
					PlanOnly:           true,
					ExpectNonEmptyPlan: true,
				},
				{
					Config:      config(`region = "us-east"`, precondition("unavailable")),
					PlanOnly:    true,
					ExpectError: regexp.MustCompile("Instance type is not available in this region"),
				},
				{
					Config:      config(`region = "missing-region"`, ""),
					PlanOnly:    true,
					ExpectError: regexp.MustCompile(`failed to get instance type availability for region "missing-region"`),
				},
				{
					Config:      config(`region = ""`, ""),
					PlanOnly:    true,
					ExpectError: regexp.MustCompile("string length must be at least 1"),
				},
			},
		})
	})
}
