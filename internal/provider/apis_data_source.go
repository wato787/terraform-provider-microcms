package provider

import (
	"context"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type apisDataSource struct{ readerConfig }
type apisData struct {
	APIs []apiSummary `tfsdk:"apis"`
}
type apiSummary struct {
	Endpoint types.String `tfsdk:"endpoint"`
	Name     types.String `tfsdk:"name"`
	Type     types.String `tfsdk:"type"`
}

func newAPIsDataSource() datasource.DataSource { return &apisDataSource{} }

func (*apisDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_apis"
}

func (*apisDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	str := schema.StringAttribute{Computed: true}
	resp.Schema = schema.Schema{Description: "List microCMS APIs in the configured service.", Attributes: map[string]schema.Attribute{
		"apis": schema.ListNestedAttribute{Computed: true, Description: "API metadata sorted by endpoint.", NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"endpoint": str, "name": str, "type": str,
		}}},
	}}
}

func (s *apisDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	if s.api == nil {
		resp.Diagnostics.AddError("Cannot list APIs", "Configure the microCMS provider first.")
		return
	}
	list, err := s.api.ListAPIs(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Cannot list microCMS APIs", err.Error())
		return
	}
	data := apisData{APIs: make([]apiSummary, 0, len(list))}
	seen := map[string]bool{}
	for _, api := range list {
		if seen[api.Endpoint] {
			resp.Diagnostics.AddError("Ambiguous API list", "Duplicate endpoint in the microCMS response.")
			return
		}
		seen[api.Endpoint] = true
		data.APIs = append(data.APIs, apiSummary{Endpoint: types.StringValue(api.Endpoint), Name: types.StringValue(api.Name), Type: types.StringValue(api.Type)})
	}
	slices.SortFunc(data.APIs, func(a, b apiSummary) int { return strings.Compare(a.Endpoint.ValueString(), b.Endpoint.ValueString()) })
	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}
