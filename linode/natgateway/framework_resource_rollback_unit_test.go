//go:build unit

package natgateway

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/linode/linodego/v3"
	"github.com/linode/terraform-provider-linode/v4/linode/helper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testNATGatewayID = 7
	testAddrA        = "192.0.2.1"
	testAddrB        = "192.0.2.2"
	testAddrC        = "192.0.2.3"
	testAddrD        = "192.0.2.4"
)

// fakeNATGatewayAPI is a stateful stand-in for the NAT Gateway API. It tracks
// the gateway's actual addresses, records every address call in order, and
// fails calls listed in failures (keys like "POST 192.0.2.4").
type fakeNATGatewayAPI struct {
	t         *testing.T
	mu        sync.Mutex
	limit     int
	addresses []string
	failures  map[string]bool
	calls     []string
}

func newFakeNATGatewayAPI(t *testing.T, limit int, initial ...string) *fakeNATGatewayAPI {
	return &fakeNATGatewayAPI{
		t:         t,
		limit:     limit,
		addresses: append([]string(nil), initial...),
		failures:  map[string]bool{},
	}
}

func (f *fakeNATGatewayAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	path := r.URL.Path
	w.Header().Set("Content-Type", "application/json")

	gatewayPath := fmt.Sprintf("/networking/natgateways/%d", testNATGatewayID)

	switch {
	case r.Method == http.MethodGet && strings.HasSuffix(path, "/networking/natgateways/settings"):
		fmt.Fprintf(w, `{"maximum_reserved_addresses_per_natgateway": %d}`, f.limit)

	case r.Method == http.MethodGet && strings.HasSuffix(path, gatewayPath):
		addrs := make([]map[string]string, 0, len(f.addresses))
		for _, a := range f.addresses {
			addrs = append(addrs, map[string]string{"address": a})
		}
		body, err := json.Marshal(map[string]any{
			"id":        testNATGatewayID,
			"region":    "us-ord",
			"label":     "gw",
			"addresses": addrs,
		})
		if err != nil {
			f.t.Errorf("failed to encode gateway: %v", err)
		}
		w.Write(body)

	case r.Method == http.MethodPost && strings.HasSuffix(path, gatewayPath+"/addresses"):
		var body struct {
			Address string `json:"address"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			f.t.Errorf("failed to decode add-address body: %v", err)
		}

		key := "POST " + body.Address
		f.calls = append(f.calls, key)
		if f.failures[key] {
			writeInjectedFailure(w)
			return
		}

		f.addresses = append(f.addresses, body.Address)
		fmt.Fprintf(w, `{"address": %q}`, body.Address)

	case r.Method == http.MethodDelete && strings.Contains(path, gatewayPath+"/addresses/"):
		addr := path[strings.LastIndex(path, "/")+1:]

		key := "DELETE " + addr
		f.calls = append(f.calls, key)
		if f.failures[key] {
			writeInjectedFailure(w)
			return
		}

		if i := slices.Index(f.addresses, addr); i >= 0 {
			f.addresses = slices.Delete(f.addresses, i, i+1)
		}
		fmt.Fprint(w, `{}`)

	default:
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"errors": [{"reason": "not found"}]}`)
	}
}

func writeInjectedFailure(w http.ResponseWriter) {
	w.WriteHeader(http.StatusBadRequest)
	fmt.Fprint(w, `{"errors": [{"reason": "injected failure"}]}`)
}

func (f *fakeNATGatewayAPI) callLog() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.calls...)
}

func (f *fakeNATGatewayAPI) currentAddresses() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.addresses...)
}

// newFakeNATGatewayResource returns a Resource whose client talks to api.
func newFakeNATGatewayResource(t *testing.T, api *fakeNATGatewayAPI) *Resource {
	t.Helper()

	server := httptest.NewServer(api)
	t.Cleanup(server.Close)

	client, err := linodego.NewClient(server.Client())
	require.NoError(t, err)

	client.SetBaseURL(server.URL)
	client.SetRetryCount(0)

	return &Resource{
		BaseResource: helper.BaseResource{
			Config: helper.BaseResourceConfig{Name: "linode_natgateway"},
			Meta:   &helper.FrameworkProviderMeta{Client: &client},
		},
	}
}

func addressSet(addrs ...string) types.Set {
	elems := make([]attr.Value, 0, len(addrs))
	for _, a := range addrs {
		elems = append(elems, types.ObjectValueMust(
			natGatewayAddressAttrTypes,
			map[string]attr.Value{"address": types.StringValue(a)},
		))
	}
	return types.SetValueMust(natGatewayAddressObjectType, elems)
}

func gatewayModel(addrs types.Set) NATGatewayModel {
	return NATGatewayModel{
		ID:             types.Int64Value(testNATGatewayID),
		Region:         types.StringValue("us-ord"),
		Label:          types.StringValue("gw"),
		UseAutoscaling: types.BoolValue(false),
		VPCSubnet:      types.ObjectNull(natGatewayVPCSubnetAttrTypes),
		Addresses:      addrs,
	}
}

func nullRawValue(ctx context.Context) tftypes.Value {
	return tftypes.NewValue(frameworkResourceSchema.Type().TerraformType(ctx), nil)
}

func tfsdkPlanFor(t *testing.T, ctx context.Context, m NATGatewayModel) tfsdk.Plan {
	t.Helper()

	plan := tfsdk.Plan{Schema: &frameworkResourceSchema, Raw: nullRawValue(ctx)}
	require.False(t, plan.Set(ctx, &m).HasError())
	return plan
}

func tfsdkStateFor(t *testing.T, ctx context.Context, m NATGatewayModel) tfsdk.State {
	t.Helper()

	state := tfsdk.State{Schema: &frameworkResourceSchema, Raw: nullRawValue(ctx)}
	require.False(t, state.Set(ctx, &m).HasError())
	return state
}

// Scenario: replacing A,B with C,D at the limit. The planned order is
// remove A, add C, remove B, add D. The add of D fails after two removals and
// one addition have succeeded, so rollback must undo them in reverse order.
func TestUpdateAddresses_RollbackReverseOrder(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	api := newFakeNATGatewayAPI(t, 2, testAddrA, testAddrB)
	api.failures["POST "+testAddrD] = true
	r := newFakeNATGatewayResource(t, api)

	diags := r.updateAddresses(ctx, testNATGatewayID, addressSet(testAddrC, testAddrD), addressSet(testAddrA, testAddrB))

	require.Len(t, diags.Errors(), 1)
	assert.Equal(t, "Failed to update the addresses of NAT Gateway (7).", diags.Errors()[0].Summary())
	assert.Empty(t, diags.Warnings(), "a successful rollback should not produce warnings")

	assert.Equal(t, []string{
		"DELETE " + testAddrA,
		"POST " + testAddrC,
		"DELETE " + testAddrB,
		"POST " + testAddrD,
		// Rollback, in reverse order of the applied operations.
		"POST " + testAddrB,
		"DELETE " + testAddrC,
		"POST " + testAddrA,
	}, api.callLog())

	assert.ElementsMatch(t, []string{testAddrA, testAddrB}, api.currentAddresses())
}

// Scenario: the same failure, but the first rollback step (re-adding B) also
// fails. Rollback must stop, report a warning, and leave the gateway in the
// state the API actually reports.
func TestUpdateAddresses_RollbackFailureReportsWarning(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	api := newFakeNATGatewayAPI(t, 2, testAddrA, testAddrB)
	api.failures["POST "+testAddrD] = true
	api.failures["POST "+testAddrB] = true
	r := newFakeNATGatewayResource(t, api)

	diags := r.updateAddresses(ctx, testNATGatewayID, addressSet(testAddrC, testAddrD), addressSet(testAddrA, testAddrB))

	require.Len(t, diags.Errors(), 1)
	require.Len(t, diags.Warnings(), 1)
	assert.Equal(t, "Failed to roll back a NAT Gateway address change.", diags.Warnings()[0].Summary())
	assert.Contains(t, diags.Warnings()[0].Detail(), "reconciled manually")

	// Rollback stops at the first failed step, so C is never removed and A is
	// never restored.
	assert.Equal(t, []string{
		"DELETE " + testAddrA,
		"POST " + testAddrC,
		"DELETE " + testAddrB,
		"POST " + testAddrD,
		"POST " + testAddrB,
	}, api.callLog())

	assert.ElementsMatch(t, []string{testAddrC}, api.currentAddresses())
}

// Scenario: Update hits the rollback-failure case above. The state written
// back must match the gateway's actual addresses (C), not the plan (C, D) or
// the prior state (A, B).
func TestUpdate_PersistsActualAddressesAfterFailedRollback(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	api := newFakeNATGatewayAPI(t, 2, testAddrA, testAddrB)
	api.failures["POST "+testAddrD] = true
	api.failures["POST "+testAddrB] = true
	r := newFakeNATGatewayResource(t, api)

	req := resource.UpdateRequest{
		Plan:  tfsdkPlanFor(t, ctx, gatewayModel(addressSet(testAddrC, testAddrD))),
		State: tfsdkStateFor(t, ctx, gatewayModel(addressSet(testAddrA, testAddrB))),
	}
	resp := resource.UpdateResponse{
		State: tfsdk.State{Schema: &frameworkResourceSchema, Raw: nullRawValue(ctx)},
	}

	r.Update(ctx, req, &resp)

	require.True(t, resp.Diagnostics.HasError())

	var persisted NATGatewayModel
	require.False(t, resp.State.Get(ctx, &persisted).HasError())

	persistedAddrs, d := natGatewayAddressStrings(ctx, persisted.Addresses)
	require.False(t, d.HasError())

	assert.ElementsMatch(t, []string{testAddrC}, persistedAddrs)
	assert.ElementsMatch(t, api.currentAddresses(), persistedAddrs)
}
