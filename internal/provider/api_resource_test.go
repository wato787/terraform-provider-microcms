package provider

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/wato787/terraform-provider-microcms/internal/client"
)

type fakeAPI struct {
	d           client.Definition
	readErr     error
	oldEndpoint string
	writes      int
}

func (f *fakeAPI) ServiceID() string { return "" }

func (f *fakeAPI) ListAPIs(context.Context) ([]client.API, error) { return []client.API{f.d.API}, nil }

func (f *fakeAPI) GetSchema(context.Context, string) (client.Schema, error) {
	return f.d.Schema, f.readErr
}

func (f *fakeAPI) CreateAPI(_ context.Context, d client.Definition) (client.Definition, error) {
	f.writes++
	f.d = d
	return d, nil
}

func (f *fakeAPI) UpdateAPI(ctx context.Context, id string, d client.Definition) (client.Definition, error) {
	f.oldEndpoint = id
	return f.CreateAPI(ctx, d)
}

func sample() apiModel {
	return apiModel{Name: types.StringValue("Notes"), Endpoint: types.StringValue("notes"), Type: types.StringValue("list"), Fields: []fieldModel{{
		ID: types.StringValue("title"), Name: types.StringValue("Title"), Kind: types.StringValue("text"), Required: types.BoolValue(true), Unique: types.BoolValue(false),
	}}}
}

func asState(t *testing.T, m apiModel) tfsdk.State {
	t.Helper()
	var resp resource.SchemaResponse
	(&apiResource{}).Schema(t.Context(), resource.SchemaRequest{}, &resp)
	s := tfsdk.State{Schema: resp.Schema}
	if d := s.Set(t.Context(), m); d.HasError() {
		t.Fatal(d)
	}
	return s
}

func asPlan(t *testing.T, m apiModel) tfsdk.Plan {
	s := asState(t, m)
	return tfsdk.Plan{Schema: s.Schema, Raw: s.Raw}
}

func TestLifecycle(t *testing.T) {
	ctx := t.Context()
	f := &fakeAPI{}
	r := apiResource{api: f}
	m := sample()
	state := asState(t, m)
	cr := resource.CreateResponse{State: tfsdk.State{Schema: state.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: asPlan(t, m)}, &cr)
	if cr.Diagnostics.HasError() || !cr.State.Raw.Equal(state.Raw) {
		t.Fatal(cr.Diagnostics)
	}
	m.Endpoint = types.StringValue("new-notes")
	m.Fields[0].Initial = types.StringValue("")
	m.Fields[0].Description = types.StringValue("Description")
	update := resource.UpdateResponse{State: cr.State}
	r.Update(ctx, resource.UpdateRequest{State: cr.State, Plan: asPlan(t, m)}, &update)
	if update.Diagnostics.HasError() || f.oldEndpoint != "notes" || f.writes != 2 || !update.State.Raw.Equal(asState(t, m).Raw) {
		t.Fatal(update.Diagnostics)
	}
	read := resource.ReadResponse{State: update.State}
	r.Read(ctx, resource.ReadRequest{State: update.State}, &read)
	if read.Diagnostics.HasError() || !read.State.Raw.Equal(update.State.Raw) {
		t.Fatal(read.Diagnostics)
	}
	var del resource.DeleteResponse
	r.Delete(ctx, resource.DeleteRequest{}, &del)
	if !del.Diagnostics.HasError() {
		t.Fatal("delete should fail")
	}
}

func TestUnsafeUpdates(t *testing.T) {
	ctx := t.Context()
	for _, mutate := range []func(*fakeAPI){
		func(f *fakeAPI) { f.d.Name = "edited" },
		func(f *fakeAPI) { f.d.CustomFields = []json.RawMessage{json.RawMessage(`{}`)} },
		func(f *fakeAPI) {
			f.d.Fields[0] = json.RawMessage(`{"fieldId":"title","kind":"text","name":"Title","required":true,"future":true}`)
		},
		func(f *fakeAPI) {
			f.d.Fields[0] = json.RawMessage(`{"fieldId":"title","kind":"text","name":"Title","required":true,"textSizeLimitValidation":{}}`)
		},
		func(f *fakeAPI) { f.readErr = &client.HTTPError{StatusCode: 403} },
	} {
		m := sample()
		d, err := m.definition()
		if err != nil {
			t.Fatal(err)
		}
		f := &fakeAPI{d: d}
		mutate(f)
		r := apiResource{api: f}
		state := asState(t, m)
		m.Name = types.StringValue("Updated")
		out := resource.UpdateResponse{State: state}
		r.Update(ctx, resource.UpdateRequest{State: state, Plan: asPlan(t, m)}, &out)
		if !out.Diagnostics.HasError() || f.writes != 0 || !state.Raw.Equal(out.State.Raw) {
			t.Fatal("unsafe update")
		}
	}
}

func TestTypeChange(t *testing.T) {
	m := sample()
	old := asState(t, m)
	m.Type = types.StringValue("object")
	var out resource.ModifyPlanResponse
	(&apiResource{}).ModifyPlan(t.Context(), resource.ModifyPlanRequest{State: old, Plan: asPlan(t, m)}, &out)
	if !out.Diagnostics.HasError() {
		t.Fatal("accepted a type change")
	}
}

func TestMissing(t *testing.T) {
	d, _ := sample().definition()
	f := &fakeAPI{d: d, readErr: &client.HTTPError{StatusCode: 404}}
	r := apiResource{api: f}
	if _, err := lookupAPI(t.Context(), r.api, "notes", confirmMissing); err == nil || errors.Is(err, errMissing) {
		t.Fatal("list and detail disagree")
	}
	if _, err := lookupAPI(t.Context(), r.api, "absent", confirmMissing); !errors.Is(err, errMissing) {
		t.Fatal("expected missing API")
	}
}

func TestFieldRules(t *testing.T) {
	m := sample()
	d, _ := m.definition()
	d.Fields[0] = json.RawMessage(`{"fieldId":"title","kind":"text","name":"Title","required":true,"description":null,"initialValue":null,"textSizeLimitValidation":null,"patternMatchValidation":null}`)
	got, err := fromDefinition(d)
	if err != nil || !reflect.DeepEqual(got, m) {
		t.Fatal("normalization failed")
	}
	m.Fields = append(m.Fields, m.Fields[0])
	if m.validate() == nil {
		t.Fatal("duplicate accepted")
	}
	m.Fields[1].ID = types.StringValue("CreatedAt")
	if m.validate() == nil {
		t.Fatal("reserved ID accepted")
	}
	m.Fields[1].ID = types.StringValue("image")
	m.Fields[1].Kind = types.StringValue("unsupported")
	if m.validate() == nil {
		t.Fatal("unsupported kind accepted")
	}
}
