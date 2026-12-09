//go:build unit

package setplanmodifiers_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/linode/terraform-provider-linode/v4/linode/helper/setplanmodifiers"
)

func TestCaseInsensitiveSet(t *testing.T) {
	testCases := []struct {
		name        string
		state, plan types.Set
		expected    types.Set
	}{
		{
			name:     "identical sets",
			state:    types.SetValueMust(types.StringType, []attr.Value{types.StringValue("foo"), types.StringValue("bar")}),
			plan:     types.SetValueMust(types.StringType, []attr.Value{types.StringValue("foo"), types.StringValue("bar")}),
			expected: types.SetValueMust(types.StringType, []attr.Value{types.StringValue("foo"), types.StringValue("bar")}),
		},
		{
			name:     "case-only change preserves state",
			state:    types.SetValueMust(types.StringType, []attr.Value{types.StringValue("foo"), types.StringValue("Bar")}),
			plan:     types.SetValueMust(types.StringType, []attr.Value{types.StringValue("foo"), types.StringValue("bar")}),
			expected: types.SetValueMust(types.StringType, []attr.Value{types.StringValue("foo"), types.StringValue("Bar")}),
		},
		{
			name:     "another case-only change preserves state",
			state:    types.SetValueMust(types.StringType, []attr.Value{types.StringValue("foo"), types.StringValue("bar")}),
			plan:     types.SetValueMust(types.StringType, []attr.Value{types.StringValue("fOO"), types.StringValue("bar")}),
			expected: types.SetValueMust(types.StringType, []attr.Value{types.StringValue("foo"), types.StringValue("bar")}),
		},
		{
			name:     "case change and addition keeps config",
			state:    types.SetValueMust(types.StringType, []attr.Value{types.StringValue("foo"), types.StringValue("bar")}),
			plan:     types.SetValueMust(types.StringType, []attr.Value{types.StringValue("fOO"), types.StringValue("bar"), types.StringValue("wow")}),
			expected: types.SetValueMust(types.StringType, []attr.Value{types.StringValue("fOO"), types.StringValue("bar"), types.StringValue("wow")}),
		},
		{
			name:     "case change and removal keeps config",
			state:    types.SetValueMust(types.StringType, []attr.Value{types.StringValue("foo"), types.StringValue("bar"), types.StringValue("wOw")}),
			plan:     types.SetValueMust(types.StringType, []attr.Value{types.StringValue("fOO"), types.StringValue("bar")}),
			expected: types.SetValueMust(types.StringType, []attr.Value{types.StringValue("fOO"), types.StringValue("bar")}),
		},
		{
			name:     "unknown plan remains unknown",
			state:    types.SetValueMust(types.StringType, []attr.Value{types.StringValue("foo")}),
			plan:     types.SetUnknown(types.StringType),
			expected: types.SetUnknown(types.StringType),
		},
		{
			name:  "unknown planned element remains unchanged",
			state: types.SetValueMust(types.StringType, []attr.Value{types.StringValue("foo")}),
			plan: types.SetValueMust(types.StringType, []attr.Value{
				types.StringValue("fOO"),
				types.StringUnknown(),
			}),
			expected: types.SetValueMust(types.StringType, []attr.Value{
				types.StringValue("fOO"),
				types.StringUnknown(),
			}),
		},
		{
			name:     "null state leaves plan unchanged",
			state:    types.SetNull(types.StringType),
			plan:     types.SetValueMust(types.StringType, []attr.Value{types.StringValue("foo")}),
			expected: types.SetValueMust(types.StringType, []attr.Value{types.StringValue("foo")}),
		},
	}

	testPlanModifier := setplanmodifiers.CaseInsensitiveSet()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			req := planmodifier.SetRequest{
				StateValue: testCase.state,
				PlanValue:  testCase.plan,
			}

			resp := planmodifier.SetResponse{
				PlanValue: req.PlanValue,
			}

			testPlanModifier.PlanModifySet(context.Background(), req, &resp)

			var diags diag.Diagnostics
			diags.Append(resp.Diagnostics...)
			if diags.HasError() {
				t.Fatalf("got error modifying plan: %v", diags.Errors())
			}

			if !resp.PlanValue.Equal(testCase.expected) {
				t.Fatalf("output plan %s does not equal expected plan %s", resp.PlanValue, testCase.expected)
			}
		})
	}
}
