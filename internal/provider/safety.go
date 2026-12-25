package provider

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// An endpoint is unique only within a service. Store the service ID (never
// credentials) in Terraform's private resource data, including saved plans.
type privateData interface {
	GetKey(context.Context, string) ([]byte, diag.Diagnostics)
	SetKey(context.Context, string, []byte) diag.Diagnostics
}

func (r *apiResource) bindService(ctx context.Context, data privateData, diags *diag.Diagnostics) {
	if r.api == nil || r.api.ServiceID() == "" {
		return
	}
	const key = "microcms_service_id"
	raw, d := data.GetKey(ctx, key)
	diags.Append(d...)
	if diags.HasError() {
		return
	}
	current := r.api.ServiceID()
	if len(raw) == 0 {
		encoded, _ := json.Marshal(current)
		diags.Append(data.SetKey(ctx, key, encoded)...)
		return
	}
	var previous string
	if json.Unmarshal(raw, &previous) != nil || previous != current {
		diags.AddError("microCMS service mismatch", "This resource or saved plan belongs to a different service. Restore the original provider configuration or import into a separate state.")
	}
}

// Normalize both sides through the same wire representation used on refresh.
// Field order and all non-default options remain significant.
func equivalent(a, b apiModel) bool {
	left, err := a.definition()
	if err != nil {
		return false
	}
	right, err := b.definition()
	if err != nil {
		return false
	}
	x, err := fromDefinition(left)
	if err != nil {
		return false
	}
	y, err := fromDefinition(right)
	return err == nil && reflect.DeepEqual(x, y)
}

func warnDestructiveChanges(old, next apiModel, d *diag.Diagnostics) {
	var changes []string
	compare := func(prefix string, before, after []fieldModel) {
		kinds := map[string]fieldModel{}
		for _, f := range after {
			if f.ID.IsUnknown() {
				return
			}
			kinds[f.ID.ValueString()] = f
		}
		for _, f := range before {
			id := f.ID.ValueString()
			replacement, ok := kinds[id]
			if !ok {
				changes = append(changes, prefix+id+" (removed)")
			} else if !replacement.Kind.IsUnknown() && !replacement.Kind.Equal(f.Kind) {
				changes = append(changes, prefix+id+" (kind changed)")
			}
		}
	}
	compare("", old.Fields, next.Fields)
	custom := map[string]customModel{}
	for _, c := range next.Custom {
		custom[c.ID.ValueString()] = c
	}
	for _, c := range old.Custom {
		id := c.ID.ValueString()
		if replacement, ok := custom[id]; ok {
			compare("custom_field."+id+".", c.Fields, replacement.Fields)
		} else {
			changes = append(changes, "custom_field."+id+" (removed)")
		}
	}
	if len(changes) > 0 {
		d.AddWarning("API fields will be removed or replaced", "microCMS replaces the entire definition. Review these changes before applying: "+strings.Join(changes, ", ")+".")
	}
}
