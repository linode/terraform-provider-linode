//go:build unit

package lkenodepool

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/linode/linodego/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestModifyPlanAutoscalerNodeCount(t *testing.T) {
	for _, tt := range []struct {
		name            string
		count           types.Int64
		configuredCount types.Int64
		min             types.Int64
		max             types.Int64
		wantCount       types.Int64
		wantUpdateCount int
		noAutoscaler    bool
	}{
		{name: "downscale fixed size", count: types.Int64Value(3), min: types.Int64Value(1), max: types.Int64Value(1), wantCount: types.Int64Value(1), wantUpdateCount: 1},
		{name: "lower maximum", count: types.Int64Value(5), min: types.Int64Value(1), max: types.Int64Value(3), wantCount: types.Int64Value(3), wantUpdateCount: 3},
		{name: "raise minimum", count: types.Int64Value(1), min: types.Int64Value(3), max: types.Int64Value(5), wantCount: types.Int64Value(3), wantUpdateCount: 3},
		{name: "within range", count: types.Int64Value(3), min: types.Int64Value(2), max: types.Int64Value(4), wantCount: types.Int64Value(3)},
		{name: "at minimum", count: types.Int64Value(2), min: types.Int64Value(2), max: types.Int64Value(4), wantCount: types.Int64Value(2)},
		{name: "at maximum", count: types.Int64Value(4), min: types.Int64Value(2), max: types.Int64Value(4), wantCount: types.Int64Value(4)},
		{name: "explicit count preserved", count: types.Int64Value(3), configuredCount: types.Int64Value(3), min: types.Int64Value(1), max: types.Int64Value(1), wantCount: types.Int64Value(3)},
		{name: "unknown configured count", count: types.Int64Unknown(), configuredCount: types.Int64Unknown(), min: types.Int64Value(1), max: types.Int64Value(1), wantCount: types.Int64Unknown()},
		{name: "unknown computed count", count: types.Int64Unknown(), min: types.Int64Value(1), max: types.Int64Value(1), wantCount: types.Int64Unknown()},
		{name: "unknown maximum", count: types.Int64Value(3), min: types.Int64Value(1), max: types.Int64Unknown(), wantCount: types.Int64Value(3)},
		{name: "unknown minimum", count: types.Int64Value(3), min: types.Int64Unknown(), max: types.Int64Value(1), wantCount: types.Int64Value(3)},
		{name: "null computed count", min: types.Int64Value(1), max: types.Int64Value(1), wantCount: types.Int64Null()},
		{name: "omitted minimum", count: types.Int64Value(3), max: types.Int64Value(1), wantCount: types.Int64Value(3)},
		{name: "omitted maximum", count: types.Int64Value(3), min: types.Int64Value(1), wantCount: types.Int64Value(3)},
		{name: "invalid bounds", count: types.Int64Value(3), min: types.Int64Value(5), max: types.Int64Value(1), wantCount: types.Int64Value(3)},
		{name: "autoscaler disabled", count: types.Int64Value(3), wantCount: types.Int64Value(3), noAutoscaler: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			stateModel := createNodePoolModel()
			stateModel.Count = tt.count
			planModel := *stateModel
			planModel.Autoscaler = []NodePoolAutoscalerModel{{Min: tt.min, Max: tt.max}}
			if tt.noAutoscaler {
				planModel.Autoscaler = nil
			}
			configModel := planModel
			configModel.Count = tt.configuredCount

			plan := tfsdk.Plan{Schema: resourceSchema}
			require.False(t, plan.Set(ctx, &planModel).HasError())
			configState := tfsdk.State{Schema: resourceSchema}
			require.False(t, configState.Set(ctx, &configModel).HasError())
			resp := resource.ModifyPlanResponse{Plan: plan}
			r := NewResource().(*Resource)
			r.ModifyPlan(ctx, resource.ModifyPlanRequest{
				Plan: plan, Config: tfsdk.Config{Schema: resourceSchema, Raw: configState.Raw},
			}, &resp)
			require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
			var result NodePoolModel
			require.False(t, resp.Plan.Get(ctx, &result).HasError())
			assert.Equal(t, tt.wantCount, result.Count)

			// Verify the adjusted plan also sends the count in the same API update
			// as the new autoscaler bounds, rather than only changing Terraform state.
			if tt.wantUpdateCount != 0 {
				var opts linodego.LKENodePoolUpdateOptions
				var diags diag.Diagnostics
				require.True(t, result.SetNodePoolUpdateOptions(ctx, &opts, &diags, stateModel, "enterprise"))
				require.False(t, diags.HasError())
				require.NotNil(t, opts.Autoscaler)
				assert.Equal(t, tt.wantUpdateCount, opts.Count)
				assert.Equal(t, int(tt.min.ValueInt64()), opts.Autoscaler.Min)
				assert.Equal(t, int(tt.max.ValueInt64()), opts.Autoscaler.Max)
				payload, err := json.Marshal(opts)
				require.NoError(t, err)
				var body map[string]any
				require.NoError(t, json.Unmarshal(payload, &body))
				assert.Equal(t, float64(tt.wantUpdateCount), body["count"])
			}
		})
	}
}

func TestModifyPlanAutoscalerDestroy(t *testing.T) {
	ctx := context.Background()
	plan := tfsdk.Plan{Schema: resourceSchema}
	require.False(t, plan.Set(ctx, (*NodePoolModel)(nil)).HasError())
	resp := resource.ModifyPlanResponse{Plan: plan}
	NewResource().(*Resource).ModifyPlan(ctx, resource.ModifyPlanRequest{Plan: plan}, &resp)
	assert.False(t, resp.Diagnostics.HasError())
	assert.True(t, resp.Plan.Raw.IsNull())
}
