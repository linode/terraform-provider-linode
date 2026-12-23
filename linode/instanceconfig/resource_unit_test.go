//go:build unit

package instanceconfig

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/linode/linodego/v3"
	"github.com/linode/terraform-provider-linode/v4/linode/helper"
	"github.com/stretchr/testify/require"
)

func TestReadResource_ConnInfo(t *testing.T) {
	tests := map[string]struct {
		publicIPs    string
		expectedHost string
	}{
		"public IPv4": {
			publicIPs:    `[{"address": "192.0.2.10"}, {"address": "192.0.2.11"}]`,
			expectedHost: "192.0.2.10",
		},
		// e.g. a Linode that only has a VPC or VLAN interface
		"no public IPv4": {
			publicIPs: `[]`,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")

				switch {
				case strings.HasSuffix(r.URL.Path, "/linode/instances/123/configs/456"):
					w.Write([]byte(`{"id": 456, "label": "my-config"}`))
				case strings.HasSuffix(r.URL.Path, "/linode/instances/123/ips"):
					w.Write([]byte(`{"ipv4": {"public": ` + tt.publicIPs + `}}`))
				case strings.HasSuffix(r.URL.Path, "/linode/instances/123"):
					w.Write([]byte(`{"id": 123, "status": "offline"}`))
				default:
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer server.Close()

			client, err := linodego.NewClient(server.Client())
			require.NoError(t, err)
			client.SetBaseURL(server.URL)

			d := Resource().TestResourceData()
			d.SetId("456")
			require.NoError(t, d.Set("linode_id", 123))

			diags := readResource(t.Context(), d, &helper.ProviderMeta{Client: client})
			require.False(t, diags.HasError(), "%v", diags)

			require.Equal(t, "my-config", d.Get("label"))
			require.Equal(t, tt.expectedHost, d.ConnInfo()["host"])
		})
	}
}
