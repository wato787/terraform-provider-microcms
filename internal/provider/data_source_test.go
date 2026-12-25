package provider

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/wato787/terraform-provider-microcms/internal/client"
)

// Deliberately implements no mutation methods.
type readOnlyAPI struct {
	list               []client.API
	schema             client.Schema
	listErr, detailErr error
	lists              int
	details            []string
}

func (c *readOnlyAPI) ListAPIs(context.Context) ([]client.API, error) {
	c.lists++
	return c.list, c.listErr
}
func (c *readOnlyAPI) GetSchema(_ context.Context, id string) (client.Schema, error) {
	c.details = append(c.details, id)
	return c.schema, c.detailErr
}

func readData(t *testing.T, source datasource.DataSource, c *readOnlyAPI, config any) datasource.ReadResponse {
	t.Helper()
	ctx := t.Context()
	var schema datasource.SchemaResponse
	source.Schema(ctx, datasource.SchemaRequest{}, &schema)
	var setup datasource.ConfigureResponse
	source.(datasource.DataSourceWithConfigure).Configure(ctx, datasource.ConfigureRequest{ProviderData: c}, &setup)
	if setup.Diagnostics.HasError() {
		t.Fatal(setup.Diagnostics)
	}
	in := tfsdk.State{Schema: schema.Schema}
	if d := in.Set(ctx, config); d.HasError() {
		t.Fatal(d)
	}
	result := datasource.ReadResponse{State: tfsdk.State{Schema: schema.Schema}}
	source.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Raw: in.Raw, Schema: schema.Schema}}, &result)
	return result
}

func TestAPIsDataSource(t *testing.T) {
	c := &readOnlyAPI{}
	for _, list := range [][]client.API{{}, {{Name: "Zulu", Endpoint: "zzz", Type: "object"}, {Name: "Alpha", Endpoint: "aaa", Type: "list"}}} {
		c.list = list
		resp := readData(t, newAPIsDataSource(), c, apisData{})
		if resp.Diagnostics.HasError() {
			t.Fatal(resp.Diagnostics)
		}
		var got apisData
		if d := resp.State.Get(t.Context(), &got); d.HasError() {
			t.Fatal(d)
		}
		if got.APIs == nil || len(got.APIs) != len(list) {
			t.Fatal("expected a non-null list of the same size")
		}
		if len(list) > 0 && (got.APIs[0].Endpoint.ValueString() != "aaa" || got.APIs[1].Type.ValueString() != "object") {
			t.Fatal("unexpected metadata or order")
		}
	}
	if c.lists != 2 || len(c.details) != 0 {
		t.Fatal("listing should perform exactly one request per read")
	}
	c.list = append(c.list, c.list[0])
	if !readData(t, newAPIsDataSource(), c, apisData{}).Diagnostics.HasError() {
		t.Fatal("accepted duplicate endpoint")
	}
	c.listErr = &client.HTTPError{StatusCode: 403}
	if !readData(t, newAPIsDataSource(), c, apisData{}).Diagnostics.HasError() {
		t.Fatal("ignored permission error")
	}
}

func TestAPIDataSource(t *testing.T) {
	m := sample()
	relation := exampleField("relation", "")
	relation.Reference = types.StringValue("categories")
	m.Fields = append(m.Fields, relation)
	d, err := m.definition()
	if err != nil {
		t.Fatal(err)
	}
	c := &readOnlyAPI{list: []client.API{{Name: "Other", Type: "object", Endpoint: "other"}, d.API}, schema: d.Schema}
	for _, custom := range []bool{false, true} {
		if custom {
			c.schema.CustomFields = []json.RawMessage{json.RawMessage(`{"fieldId":"card","name":"Card","fieldOrderByColumn":[["heading"],["photo"]],"fields":[{"fieldId":"heading","name":"Heading","kind":"text"},{"fieldId":"photo","name":"Photo","kind":"media","imageSizeValidation":{"imageSize":{"width":640}}}]}`)}
		}
		resp := readData(t, newAPIDataSource(), c, apiData{Endpoint: m.Endpoint})
		if resp.Diagnostics.HasError() {
			t.Fatal(resp.Diagnostics)
		}
		var got apiData
		if d := resp.State.Get(t.Context(), &got); d.HasError() {
			t.Fatal(d)
		}
		if !m.Name.Equal(got.Name) || !m.Type.Equal(got.Type) || !m.Endpoint.Equal(got.Endpoint) || !reflect.DeepEqual(got.Fields, m.Fields) {
			t.Fatal("lost field order, reference or metadata")
		}
		if custom {
			if len(got.Custom) != 1 || !reflect.DeepEqual(got.Custom[0].Columns, [][]string{{"heading"}, {"photo"}}) || got.Custom[0].Fields[1].Options.ValueString() != `{"imageSizeValidation":{"imageSize":{"width":640}}}` {
				t.Fatal("lost custom layout or settings")
			}
		} else if got.Custom == nil || len(got.Custom) != 0 {
			t.Fatal("expected empty custom_fields")
		}
	}
	if c.lists != 2 || !reflect.DeepEqual(c.details, []string{"notes", "notes"}) {
		t.Fatal("unexpected lookups")
	}
}

func TestAPIDataSourceErrors(t *testing.T) {
	for _, tc := range []struct {
		id      string
		status  int
		message string
	}{
		{"../bad", 0, "Invalid API endpoint"}, {"missing", 500, "API not found"}, {"notes", 404, "404"}, {"notes", 500, "500"}, {"notes", 403, "403"}, {"notes", 429, "429"},
	} {
		c := &readOnlyAPI{list: []client.API{{Endpoint: "notes", Name: "Notes", Type: "list"}}, detailErr: &client.HTTPError{StatusCode: tc.status}}
		result := readData(t, newAPIDataSource(), c, apiData{Endpoint: types.StringValue(tc.id)})
		if !result.Diagnostics.HasError() || !strings.Contains(result.Diagnostics[0].Summary()+result.Diagnostics[0].Detail(), tc.message) {
			t.Fatalf("unexpected diagnostic: %v", result.Diagnostics)
		}
		if tc.id == "missing" && len(c.details) > 0 {
			t.Fatal("looked up missing endpoint")
		}
		if tc.status == 0 && c.lists != 0 {
			t.Fatal("invalid ID reached API")
		}
	}
}
