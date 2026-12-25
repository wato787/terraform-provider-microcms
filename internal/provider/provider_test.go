package provider

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestConfigure(t *testing.T) {
	ctx := context.Background()
	p := New("dev")()
	var schema provider.SchemaResponse
	p.Schema(ctx, provider.SchemaRequest{}, &schema)
	if !schema.Schema.Attributes["api_key"].IsSensitive() {
		t.Fatal("key must be sensitive")
	}
	null := types.StringNull()
	str := types.StringValue
	for _, tc := range []struct {
		name  string
		input model
		want  config
	}{
		{"environment", model{null, null}, config{"env-service", "env-secret"}},
		{"explicit", model{str("terraform"), str("test-secret")}, config{"terraform", "test-secret"}},
		{"mixed", model{str("terraform"), null}, config{"terraform", "env-secret"}},
		{"empty", model{str(""), null}, config{}},
		{"blank key", model{null, str(" ")}, config{}},
		{"invalid host", model{str("bad.example"), null}, config{}},
		{"invalid key", model{null, str("test-secret\n")}, config{}},
		{"unknown", model{types.StringUnknown(), null}, config{}},
		{"unknown key", model{null, types.StringUnknown()}, config{}},
		{"missing", model{null, null}, config{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("MICROCMS_SERVICE_ID", "env-service")
			t.Setenv("MICROCMS_API_KEY", "env-secret")
			if tc.name == "missing" {
				t.Setenv("MICROCMS_SERVICE_ID", "")
				t.Setenv("MICROCMS_API_KEY", "")
			}
			state := tfsdk.State{Schema: schema.Schema}
			if d := state.Set(ctx, tc.input); d.HasError() {
				t.Fatal(d)
			}
			req := provider.ConfigureRequest{Config: tfsdk.Config{Raw: state.Raw, Schema: schema.Schema}}
			var resp provider.ConfigureResponse
			p.Configure(ctx, req, &resp)
			for _, d := range resp.Diagnostics {
				if strings.Contains(d.Detail()+d.Summary(), "secret") {
					t.Fatal("key leaked")
				}
			}
			if tc.want == (config{}) {
				if !resp.Diagnostics.HasError() || resp.ResourceData != nil || resp.DataSourceData != nil {
					t.Fatal("invalid configuration accepted")
				}
			} else if resp.Diagnostics.HasError() || resp.ResourceData != tc.want || resp.DataSourceData != tc.want {
				t.Fatal("unexpected configuration")
			}
		})
	}
}
