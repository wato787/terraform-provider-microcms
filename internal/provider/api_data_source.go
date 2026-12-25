package provider

import (
	"context"
	"errors"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type readerConfig struct{ api apiReader }

func (c *readerConfig) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	api, ok := req.ProviderData.(apiReader)
	if !ok {
		resp.Diagnostics.AddError("Invalid provider data", "Expected a microCMS API reader.")
		return
	}
	c.api = api
}

type apiDataSource struct{ readerConfig }

type apiData struct {
	Endpoint types.String `tfsdk:"endpoint"`
	Name     types.String `tfsdk:"name"`
	Type     types.String `tfsdk:"type"`
	Fields   []fieldModel `tfsdk:"fields"`
	Custom   []customData `tfsdk:"custom_fields"`
}
type customData struct {
	ID      types.String `tfsdk:"id"`
	Name    types.String `tfsdk:"name"`
	Columns [][]string   `tfsdk:"columns"`
	Fields  []fieldModel `tfsdk:"fields"`
}

func newAPIDataSource() datasource.DataSource { return &apiDataSource{} }

func (*apiDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_api"
}

func fieldList() schema.ListNestedAttribute {
	str := schema.StringAttribute{Computed: true}
	flag := schema.BoolAttribute{Computed: true}
	return schema.ListNestedAttribute{
		Computed: true, Description: "Fields in microCMS display order.",
		NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"id": str, "name": str, "kind": str, "required": flag, "is_unique": flag, "description": str,
			"initial_value": str, "reference": str,
			"options_json": schema.StringAttribute{Computed: true, Description: "Normalized kind-specific settings as JSON, or null when omitted."},
		}},
	}
}

func (*apiDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	str := schema.StringAttribute{Computed: true}
	resp.Schema = schema.Schema{
		Description: "Read a microCMS API definition by endpoint without managing it.",
		Attributes: map[string]schema.Attribute{
			"endpoint": schema.StringAttribute{Required: true, Description: "Endpoint in the configured service."},
			"name":     str, "type": str, "fields": fieldList(),
			"custom_fields": schema.ListNestedAttribute{Computed: true, Description: "Custom field definitions and their column layouts.", NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
				"id": str, "name": str, "fields": fieldList(),
				"columns": schema.ListAttribute{Computed: true, ElementType: types.ListType{ElemType: types.StringType}},
			}}},
		},
	}
}

func checkEndpoint(id types.String, d *diag.Diagnostics) {
	if !id.IsUnknown() && !endpointRE.MatchString(id.ValueString()) {
		d.AddAttributeError(path.Root("endpoint"), "Invalid API endpoint", "Expected an endpoint matching "+endpointRE.String()+".")
	}
}

func (*apiDataSource) ValidateConfig(ctx context.Context, req datasource.ValidateConfigRequest, resp *datasource.ValidateConfigResponse) {
	var id types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("endpoint"), &id)...)
	if !resp.Diagnostics.HasError() {
		checkEndpoint(id, &resp.Diagnostics)
	}
}

func (s *apiDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var id types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("endpoint"), &id)...)
	if resp.Diagnostics.HasError() {
		return
	}
	checkEndpoint(id, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	if id.IsUnknown() || s.api == nil {
		resp.Diagnostics.AddError("Cannot read API", "A configured provider and a known endpoint are required.")
		return
	}
	m, err := lookupAPI(ctx, s.api, id.ValueString(), requireListed)
	if errors.Is(err, errMissing) {
		resp.Diagnostics.AddAttributeError(path.Root("endpoint"), "API not found", "Endpoint "+id.ValueString()+" was not found in the API list. Check the service, endpoint and API key permissions.")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Cannot read microCMS API", err.Error())
		return
	}
	data := apiData{Endpoint: m.Endpoint, Name: m.Name, Type: m.Type, Fields: m.Fields, Custom: make([]customData, 0, len(m.Custom))}
	for _, c := range m.Custom {
		data.Custom = append(data.Custom, customData{ID: c.ID, Name: c.Name, Columns: c.Columns, Fields: c.Fields})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}
