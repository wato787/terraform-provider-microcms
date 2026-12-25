package provider

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/wato787/terraform-provider-microcms/internal/client"
)

type apiClient interface {
	ServiceID() string
	ListAPIs(context.Context) ([]client.API, error)
	GetSchema(context.Context, string) (client.Schema, error)
	CreateAPI(context.Context, client.Definition) (client.Definition, error)
	UpdateAPI(context.Context, string, client.Definition) (client.Definition, error)
}

type apiResource struct{ api apiClient }

func newAPIResource() resource.Resource { return &apiResource{} }

func (*apiResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_api"
}

func (*apiResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	required := schema.StringAttribute{Required: true}
	optional := schema.StringAttribute{Optional: true}
	flag := schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)}
	field := schema.ListNestedBlock{NestedObject: schema.NestedBlockObject{Attributes: map[string]schema.Attribute{
		"id": required, "name": required, "kind": required, "required": flag, "is_unique": flag, "description": optional, "initial_value": optional,
		"reference":    schema.StringAttribute{Optional: true, Description: "Target API endpoint for relation or relationList."},
		"options_json": schema.StringAttribute{Optional: true, Description: "Kind-specific microCMS options encoded with jsonencode."},
	}}}
	custom := schema.ListNestedBlock{NestedObject: schema.NestedBlockObject{
		Attributes: map[string]schema.Attribute{"id": required, "name": required, "columns": schema.ListAttribute{Required: true, ElementType: types.ListType{ElemType: types.StringType}}},
		Blocks:     map[string]schema.Block{"field": field},
	}}
	resp.Schema = schema.Schema{
		Description: "A microCMS API with ordered fields. Updates require an empty API. Remote deletion is unsupported.",
		Attributes:  map[string]schema.Attribute{"name": required, "endpoint": required, "type": required},
		Blocks:      map[string]schema.Block{"field": field, "custom_field": custom},
	}
}

func (r *apiResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(apiClient)
	if !ok {
		resp.Diagnostics.AddError("Invalid provider data", "Expected a microCMS client.")
		return
	}
	r.api = c
}

func (*apiResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var m apiModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if !resp.Diagnostics.HasError() {
		if err := m.validate(); err != nil {
			resp.Diagnostics.AddError("Invalid API configuration", err.Error())
		}
	}
}

func (r *apiResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		resp.Diagnostics.AddError("API deletion unavailable", "microCMS does not support deleting an API via the management API. Remove it manually and refresh, or use a removed block with destroy = false to stop managing it.")
		return
	}
	r.bindService(ctx, resp.Private, &resp.Diagnostics)
	if resp.Diagnostics.HasError() || req.State.Raw.IsNull() {
		return
	}
	var old, next apiModel
	resp.Diagnostics.Append(req.State.Get(ctx, &old)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &next)...)
	if resp.Diagnostics.HasError() {
		return
	}
	warnDestructiveChanges(old, next, &resp.Diagnostics)
	if !next.Type.IsUnknown() && !old.Type.Equal(next.Type) {
		resp.Diagnostics.AddAttributeError(path.Root("type"), "Cannot change API type", "microCMS does not allow switching between list and object.")
	}
}

var errMissing = errors.New("API not found")

func (r *apiResource) lookup(ctx context.Context, id string) (apiModel, error) {
	var zero apiModel
	list, err := r.api.ListAPIs(ctx)
	if err != nil {
		return zero, err
	}
	var match *client.API
	for i := range list {
		if list[i].Endpoint == id {
			if match != nil {
				return zero, errors.New("duplicate endpoint in API list")
			}
			match = &list[i]
		}
	}
	s, err := r.api.GetSchema(ctx, id)
	if err != nil {
		var status *client.HTTPError
		if match == nil && errors.As(err, &status) && status.StatusCode == http.StatusNotFound {
			return zero, errMissing
		}
		return zero, err
	}
	if match == nil {
		return zero, errors.New("API list and detail disagree; retry after checking the endpoint")
	}
	return fromDefinition(client.Definition{API: *match, Schema: s})
}

func (r *apiResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	r.bindService(ctx, resp.Private, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var old apiModel
	resp.Diagnostics.Append(req.State.Get(ctx, &old)...)
	if resp.Diagnostics.HasError() {
		return
	}
	m, err := r.lookup(ctx, old.Endpoint.ValueString())
	if errors.Is(err, errMissing) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Cannot read API", err.Error())
		return
	}
	preserveOptions(&m, old)
	resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
}

func (r *apiResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	r.bindService(ctx, resp.Private, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	r.write(ctx, req.Plan, nil, &resp.State, &resp.Diagnostics)
}

func (r *apiResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	r.bindService(ctx, resp.Private, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var old apiModel
	resp.Diagnostics.Append(req.State.Get(ctx, &old)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.write(ctx, req.Plan, &old, &resp.State, &resp.Diagnostics)
}

func (r *apiResource) write(ctx context.Context, plan tfsdk.Plan, old *apiModel, state *tfsdk.State, diags *diag.Diagnostics) {
	var m apiModel
	diags.Append(plan.Get(ctx, &m)...)
	if diags.HasError() {
		return
	}
	d, err := m.definition()
	if err != nil {
		diags.AddError("Invalid API definition", err.Error())
		return
	}
	var saved client.Definition
	if old == nil {
		saved, err = r.api.CreateAPI(ctx, d)
	} else {
		id := old.Endpoint.ValueString()
		fresh, readErr := r.lookup(ctx, id)
		if readErr != nil {
			diags.AddError("Cannot verify API before update", readErr.Error())
			return
		}
		if !equivalent(*old, fresh) || !old.Type.Equal(m.Type) {
			diags.AddError("Unsafe API update", "The API changed after planning or its type changed. Review a new plan.")
			return
		}
		if equivalent(fresh, m) {
			// Terraform still needs to record the configured spelling of options_json.
			diags.Append(state.Set(ctx, m)...)
			return
		}
		saved, err = r.api.UpdateAPI(ctx, id, d)
	}
	if err != nil {
		detail := err.Error() + ". Check the remote API before retrying."
		if old != nil {
			detail += " Updates require zero saved entries, including drafts."
		}
		diags.AddError("Cannot save microCMS API", detail)
		return
	}
	actual, err := fromDefinition(saved)
	if err != nil {
		diags.AddError("API saved but response unsupported", err.Error()+" Check the remote API before retrying.")
		return
	}
	preserveOptions(&actual, m)
	diags.Append(state.Set(ctx, actual)...)
}

func (*apiResource) Delete(_ context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.Diagnostics.AddError("API deletion unavailable", "Delete the API manually in microCMS and refresh, or use terraform state rm to stop managing it without deleting it.")
}

func (*apiResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if !endpointRE.MatchString(req.ID) {
		resp.Diagnostics.AddError("Invalid import ID", fmt.Sprintf("Expected an endpoint matching %s", endpointRE))
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("endpoint"), req, resp)
}
