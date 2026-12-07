//go:build unit

package instancetypes

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/linode/linodego/v3"
	"github.com/linode/terraform-provider-linode/v4/linode/helper"
	"github.com/linode/terraform-provider-linode/v4/linode/helper/frameworkfilter"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListInstanceTypesInRegion(t *testing.T) {
	tests := []struct {
		name         string
		region       string
		availability string
		status       int
		typesStatus  int
		want         []string
		wantError    string
	}{
		{
			name: "without region", want: []string{"available", "unavailable", "missing"},
		},
		{
			name: "available plans", region: "us-east",
			availability: `[{"region":"us-east","plan":"available","available":true},{"region":"us-east","plan":"unavailable","available":false}]`,
			want:         []string{"available"},
		},
		{
			name: "no available plans", region: "us-east", availability: `[]`, want: []string{},
		},
		{
			name: "availability error", region: "us-east", status: http.StatusForbidden,
			wantError: `failed to get instance type availability for region "us-east"`,
		},
		{
			name: "types error", region: "us-east", typesStatus: http.StatusForbidden,
			wantError: "forbidden",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			availabilityCalls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch req.URL.Path {
				case "/v4/linode/types":
					assert.JSONEq(t, `{"+and":[],"+order":"asc","+order_by":"label"}`, req.Header.Get("X-Filter"))
					if tt.typesStatus != 0 {
						w.WriteHeader(tt.typesStatus)
						_, _ = w.Write([]byte(`{"errors":[{"reason":"forbidden"}]}`))
						return
					}
					assert.NoError(t, json.NewEncoder(w).Encode(map[string]any{
						"data": []linodego.LinodeType{
							{ID: "available", Label: "Linode available"},
							{ID: "unavailable", Label: "Linode unavailable"},
							{ID: "missing", Label: "Linode missing"},
							{ID: "other", Label: "Other"},
						},
						"page": 1, "pages": 1, "results": 4,
					}))
				case "/v4/regions/us-east/availability":
					availabilityCalls++
					if tt.status != 0 {
						w.WriteHeader(tt.status)
						_, _ = w.Write([]byte(`{"errors":[{"reason":"forbidden"}]}`))
						return
					}
					_, _ = w.Write([]byte(tt.availability))
				default:
					t.Errorf("unexpected request: %s", req.URL.Path)
					http.NotFound(w, req)
				}
			}))
			defer server.Close()

			client, err := linodego.NewClient(server.Client())
			require.NoError(t, err)
			client.SetBaseURL(server.URL)
			client.SetAPIVersion("v4")
			result, diagnostic := filterConfig.GetAndFilter(context.Background(), &client,
				frameworkfilter.FiltersModelType{{
					Name: types.StringValue("label"), Values: []types.String{types.StringValue("Linode")},
					MatchBy: types.StringValue("substring"),
				}}, listInstanceTypesInRegion(tt.region), types.StringValue("asc"), types.StringValue("label"))
			if tt.wantError != "" {
				require.NotNil(t, diagnostic)
				assert.Contains(t, diagnostic.Detail(), tt.wantError)
				if tt.typesStatus != 0 {
					assert.Zero(t, availabilityCalls)
				}
				return
			}
			require.Nil(t, diagnostic)
			var ids []string
			for _, instanceType := range helper.AnySliceToTyped[linodego.LinodeType](result) {
				ids = append(ids, instanceType.ID)
			}
			assert.Equal(t, tt.want, append([]string{}, ids...))
			if tt.region == "" {
				assert.Zero(t, availabilityCalls)
			} else {
				assert.Equal(t, 1, availabilityCalls)
			}
		})
	}
}

func TestListInstanceTypesInRegionAPIFilter(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch req.URL.Path {
		case "/v4/linode/types":
			assert.JSONEq(t, `{"+and":[{"+or":[{"class":"standard"}]}],"+order":"desc"}`, req.Header.Get("X-Filter"))
			assert.NoError(t, json.NewEncoder(w).Encode(map[string]any{
				"data": []linodego.LinodeType{
					{ID: "available", Class: linodego.ClassStandard},
					{ID: "unavailable", Class: linodego.ClassStandard},
				},
				"page": 1, "pages": 1, "results": 2,
			}))
		case "/v4/regions/us-east/availability":
			assert.NoError(t, json.NewEncoder(w).Encode([]linodego.RegionAvailability{
				{Plan: "available", Available: true},
				{Plan: "unavailable", Available: false},
				{Plan: "different-class", Available: true},
			}))
		default:
			t.Errorf("unexpected request: %s", req.URL.Path)
			http.NotFound(w, req)
		}
	}))
	defer server.Close()

	client, err := linodego.NewClient(server.Client())
	require.NoError(t, err)
	client.SetBaseURL(server.URL)
	client.SetAPIVersion("v4")
	result, diagnostic := filterConfig.GetAndFilter(context.Background(), &client,
		frameworkfilter.FiltersModelType{{
			Name: types.StringValue("class"), Values: []types.String{types.StringValue("standard")},
			MatchBy: types.StringValue("exact"),
		}}, listInstanceTypesInRegion("us-east"), types.StringNull(), types.StringNull())
	require.Nil(t, diagnostic)
	instanceTypes := helper.AnySliceToTyped[linodego.LinodeType](result)
	require.Len(t, instanceTypes, 1)
	assert.Equal(t, "available", instanceTypes[0].ID)
}
