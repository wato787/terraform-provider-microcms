package provider

import (
	"context"
	"os"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/wato787/terraform-provider-microcms/internal/client"
)

type microCMS struct{ version string }
type model struct {
	ServiceID types.String `tfsdk:"service_id"`
	APIKey    types.String `tfsdk:"api_key"`
}

type config struct{ serviceID, apiKey string }

func New(version string) func() provider.Provider {
	return func() provider.Provider { return &microCMS{version: version} }
}

func (p *microCMS) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "microcms"
	resp.Version = p.version
}

func (*microCMS) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Unofficial provider for microCMS.",
		Attributes: map[string]schema.Attribute{
			"service_id": schema.StringAttribute{Optional: true, Description: "Service ID without the domain. Defaults to MICROCMS_SERVICE_ID."},
			"api_key":    schema.StringAttribute{Optional: true, Sensitive: true, Description: "Management API key. Prefer the MICROCMS_API_KEY environment variable."},
		},
	}
}

func resolve(v types.String, attr, env string, d *diag.Diagnostics) string {
	if v.IsUnknown() {
		d.AddAttributeError(path.Root(attr), "Unknown provider setting", "Set "+attr+" to a known value before planning.")
		return ""
	}
	value := v.ValueString()
	if v.IsNull() {
		value = os.Getenv(env)
	}
	if strings.TrimSpace(value) == "" {
		d.AddAttributeError(path.Root(attr), "Missing provider setting", "Set "+attr+" or omit it and set "+env+".")
		return ""
	}
	return value
}

func (*microCMS) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var m model
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	c := config{
		serviceID: resolve(m.ServiceID, "service_id", "MICROCMS_SERVICE_ID", &resp.Diagnostics),
		apiKey:    resolve(m.APIKey, "api_key", "MICROCMS_API_KEY", &resp.Diagnostics),
	}
	if c.serviceID != "" && !client.ValidServiceID(c.serviceID) {
		resp.Diagnostics.AddAttributeError(path.Root("service_id"), "Invalid service ID", "Use a lowercase service ID without a URL or domain.")
	}
	if c.apiKey != "" && !client.ValidKey(c.apiKey) {
		resp.Diagnostics.AddAttributeError(path.Root("api_key"), "Invalid API key", "Use printable ASCII characters without spaces.")
	}
	if resp.Diagnostics.HasError() {
		return
	}
	api, err := client.New(c.serviceID, c.apiKey)
	if err != nil {
		resp.Diagnostics.AddError("Invalid microCMS configuration", err.Error())
		return
	}
	resp.ResourceData = api
	resp.DataSourceData = api
}

func (*microCMS) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{newAPIResource}
}
func (*microCMS) DataSources(context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{newAPIDataSource, newAPIsDataSource}
}
