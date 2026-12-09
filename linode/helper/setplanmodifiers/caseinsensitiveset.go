package setplanmodifiers

import (
	"context"
	"strings"

	"github.com/hashicorp/go-set/v3"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// CaseInsensitiveSet keeps the prior set when the planned set differs only by
// case. Sets with membership changes remain as configured.
//
// NOTE: This is not implemented as custom type because custom type semantic equality
// checks do not have granular control over diffs.
func CaseInsensitiveSet() planmodifier.Set {
	return &caseInsensitiveSetPlanModifier{}
}

type caseInsensitiveSetPlanModifier struct{}

func (d *caseInsensitiveSetPlanModifier) Description(ctx context.Context) string {
	return "Keeps the prior set when the planned set differs only by case."
}

func (d *caseInsensitiveSetPlanModifier) MarkdownDescription(ctx context.Context) string {
	return d.Description(ctx)
}

func (d *caseInsensitiveSetPlanModifier) PlanModifySet(ctx context.Context, req planmodifier.SetRequest, resp *planmodifier.SetResponse) {
	if req.StateValue.IsNull() || req.StateValue.IsUnknown() ||
		req.PlanValue.IsNull() || req.PlanValue.IsUnknown() {
		return
	}

	if containsUnknownElement(req.PlanValue) {
		resp.PlanValue = types.SetUnknown(req.PlanValue.ElementType(ctx))
		return
	}

	planned, ok := lowercaseElements(req.PlanValue)
	if !ok {
		return
	}

	prior, ok := lowercaseElements(req.StateValue)
	if !ok {
		return
	}

	if planned.Equal(prior) {
		resp.PlanValue = req.StateValue
	}
}

func containsUnknownElement(tfSet types.Set) bool {
	for _, elem := range tfSet.Elements() {
		if elem.IsUnknown() {
			return true
		}
	}
	return false
}

func lowercaseElements(tfSet types.Set) (*set.Set[string], bool) {
	elements := tfSet.Elements()
	result := set.New[string](len(elements))
	for _, elem := range elements {
		str, ok := elem.(types.String)
		if !ok || str.IsNull() || str.IsUnknown() {
			return nil, false
		}
		result.Insert(strings.ToLower(str.ValueString()))
	}
	return result, true
}
