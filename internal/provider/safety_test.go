package provider

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/wato787/terraform-provider-microcms/internal/client"
)

type privateMap map[string][]byte

func (p privateMap) GetKey(_ context.Context, k string) ([]byte, diag.Diagnostics) { return p[k], nil }
func (p privateMap) SetKey(_ context.Context, k string, v []byte) diag.Diagnostics {
	p[k] = v
	return nil
}

func TestBindService(t *testing.T) {
	data := privateMap{}
	for _, tc := range []struct {
		service, key string
		mismatch     bool
	}{
		{"first", "secret-one", false}, {"first", "secret-two", false}, {"second", "secret-two", true},
	} {
		c, err := client.New(tc.service, tc.key)
		if err != nil {
			t.Fatal(err)
		}
		var d diag.Diagnostics
		(&apiResource{api: c}).bindService(t.Context(), data, &d)
		if d.HasError() != tc.mismatch || string(data["microcms_service_id"]) != `"first"` {
			t.Fatalf("unexpected binding: %v", d)
		}
	}
}

func TestStateOnlyUpdate(t *testing.T) {
	old := sample()
	old.Fields = append(old.Fields, exampleField("number", `{"initialValue":10,"numberSizeLimitValidation":{"numberSize":{"max":15}}}`))
	old.Custom = []customModel{{ID: types.StringValue("card"), Name: types.StringValue("Card"), Columns: [][]string{{"testmediaList"}}, Fields: []fieldModel{exampleField("mediaList", "")}}}
	d, err := old.definition()
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeAPI{d: d}
	r := apiResource{api: f}
	prior := asState(t, old)
	next, err := fromDefinition(d)
	if err != nil {
		t.Fatal(err)
	}
	next.Fields[1].Options = types.StringValue(`{ "numberSizeLimitValidation": {"numberSize":{"min":null,"max":15}}, "initialValue":10 }`)
	next.Custom[0].Fields[0].Options = types.StringValue(`{"mediaListLayout":"HORIZONTAL_SCROLL"}`)
	out := resource.UpdateResponse{State: prior}
	r.Update(t.Context(), resource.UpdateRequest{State: prior, Plan: asPlan(t, next)}, &out)
	if out.Diagnostics.HasError() || f.writes != 0 || !out.State.Raw.Equal(asState(t, next).Raw) {
		t.Fatalf("unexpected write or state: %v", out.Diagnostics)
	}
	read := resource.ReadResponse{State: out.State}
	r.Read(t.Context(), resource.ReadRequest{State: out.State}, &read)
	if read.Diagnostics.HasError() || !read.State.Raw.Equal(out.State.Raw) {
		t.Fatal("perpetual diff after refresh", read.Diagnostics)
	}
	next.Custom[0].Fields[0].Options = types.StringValue(`{"mediaListLayout":"GRID_2"}`)
	updated := resource.UpdateResponse{State: read.State}
	r.Update(t.Context(), resource.UpdateRequest{State: read.State, Plan: asPlan(t, next)}, &updated)
	if updated.Diagnostics.HasError() || f.writes != 1 {
		t.Fatal("missed actual change", updated.Diagnostics)
	}
}

func TestOrderedFieldsAndDrift(t *testing.T) {
	old := sample()
	old.Fields = append(old.Fields, exampleField("boolean", ""))
	d, _ := old.definition()
	f := &fakeAPI{d: d}
	f.d.Fields[0], f.d.Fields[1] = f.d.Fields[1], f.d.Fields[0]
	r := apiResource{api: f}
	prior := asState(t, old)
	out := resource.UpdateResponse{State: prior}
	r.Update(t.Context(), resource.UpdateRequest{State: prior, Plan: asPlan(t, old)}, &out)
	if !out.Diagnostics.HasError() || f.writes != 0 || !out.State.Raw.Equal(prior.Raw) {
		t.Fatal("stale plan should fail even for a state-only change")
	}
}

func TestRemovalDiagnostics(t *testing.T) {
	before := sample()
	before.Fields = append(before.Fields, exampleField("media", ""))
	before.Custom = []customModel{{ID: types.StringValue("card"), Fields: []fieldModel{exampleField("text", "")}}, {ID: types.StringValue("banner")}}
	after := sample()
	after.Fields[0].Kind = types.StringValue("textArea")
	after.Custom = []customModel{{ID: types.StringValue("card")}}
	var d diag.Diagnostics
	warnDestructiveChanges(before, after, &d)
	if len(d) != 1 || d.HasError() {
		t.Fatal(d)
	}
	for _, id := range []string{"title (kind changed)", "testmedia (removed)", "custom_field.card.testtext", "custom_field.banner"} {
		if !strings.Contains(d[0].Detail(), id) {
			t.Error("missing warning for", id)
		}
	}
}
