package provider

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/wato787/terraform-provider-microcms/internal/client"
)

type apiModel struct {
	Name     types.String `tfsdk:"name"`
	Endpoint types.String `tfsdk:"endpoint"`
	Type     types.String `tfsdk:"type"`
	Fields   []fieldModel `tfsdk:"field"`
}

type fieldModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Kind        types.String `tfsdk:"kind"`
	Required    types.Bool   `tfsdk:"required"`
	Unique      types.Bool   `tfsdk:"is_unique"`
	Description types.String `tfsdk:"description"`
	Initial     types.String `tfsdk:"initial_value"`
}

type textField struct {
	ID          string          `json:"fieldId"`
	Name        string          `json:"name"`
	Kind        string          `json:"kind"`
	Required    bool            `json:"required"`
	Unique      bool            `json:"isUnique"`
	Description *string         `json:"description,omitempty"`
	Initial     *string         `json:"initialValue,omitempty"`
	Size        json.RawMessage `json:"textSizeLimitValidation,omitempty"`
	Pattern     json.RawMessage `json:"patternMatchValidation,omitempty"`
}

var endpointRE = regexp.MustCompile(`^[a-z0-9_-]{3,32}$`)
var fieldRE = regexp.MustCompile(`^[a-zA-Z0-9_-]{2,20}$`)

func (m apiModel) validate() error {
	if !m.Endpoint.IsUnknown() && !endpointRE.MatchString(m.Endpoint.ValueString()) {
		return errors.New("endpoint must match [a-z0-9_-]{3,32}")
	}
	if !m.Type.IsUnknown() && m.Type.ValueString() != "list" && m.Type.ValueString() != "object" {
		return errors.New("type must be list or object")
	}
	if !m.Name.IsUnknown() && (strings.TrimSpace(m.Name.ValueString()) == "" || utf8.RuneCountInString(m.Name.ValueString()) > 300) {
		return errors.New("name must contain 1–300 characters")
	}
	if len(m.Fields) == 0 {
		return errors.New("at least one field block is required")
	}
	seen := map[string]bool{}
	for i, f := range m.Fields {
		if !f.Kind.IsUnknown() && f.Kind.ValueString() != "text" {
			return fmt.Errorf("field[%d]: only text fields are supported", i)
		}
		if !f.Name.IsUnknown() && (strings.TrimSpace(f.Name.ValueString()) == "" || utf8.RuneCountInString(f.Name.ValueString()) > 100) {
			return fmt.Errorf("field[%d]: expected a name of 1–100 characters", i)
		}
		if f.ID.IsUnknown() {
			continue
		}
		id := f.ID.ValueString()
		switch strings.ToLower(id) {
		case "id", "createdat", "updatedat", "publishedat", "revisedat", "fieldid":
			return fmt.Errorf("field[%d]: reserved ID", i)
		}
		if !fieldRE.MatchString(id) || seen[id] {
			return fmt.Errorf("field[%d]: expected a unique ID matching [a-zA-Z0-9_-]{2,20}", i)
		}
		seen[id] = true
	}
	return nil
}

func (m apiModel) definition() (client.Definition, error) {
	if err := m.validate(); err != nil {
		return client.Definition{}, err
	}
	d := client.Definition{API: client.API{Name: m.Name.ValueString(), Endpoint: m.Endpoint.ValueString(), Type: m.Type.ValueString()}}
	for _, f := range m.Fields {
		if f.Required.IsUnknown() || f.Unique.IsUnknown() || f.Initial.IsUnknown() || f.Description.IsUnknown() || f.ID.IsUnknown() || f.Name.IsUnknown() || f.Kind.IsUnknown() {
			return d, errors.New("field values must be known before applying")
		}
		raw, err := json.Marshal(textField{ID: f.ID.ValueString(), Name: f.Name.ValueString(), Kind: f.Kind.ValueString(), Required: f.Required.ValueBool(), Unique: f.Unique.ValueBool(), Description: f.Description.ValueStringPointer(), Initial: f.Initial.ValueStringPointer()})
		if err != nil {
			return d, err
		}
		d.Fields = append(d.Fields, raw)
	}
	return d, nil
}

func fromDefinition(d client.Definition) (apiModel, error) {
	m := apiModel{Name: types.StringValue(d.Name), Endpoint: types.StringValue(d.Endpoint), Type: types.StringValue(d.Type)}
	if len(d.CustomFields) > 0 {
		return m, errors.New("custom fields cannot be managed safely yet")
	}
	for i, raw := range d.Fields {
		var f textField
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if dec.Decode(&f) != nil || !emptyValidation(f.Size) || !emptyValidation(f.Pattern) {
			return m, fmt.Errorf("field[%d]: unsupported settings; refusing a lossy conversion", i)
		}
		m.Fields = append(m.Fields, fieldModel{ID: types.StringValue(f.ID), Name: types.StringValue(f.Name), Kind: types.StringValue(f.Kind), Required: types.BoolValue(f.Required), Unique: types.BoolValue(f.Unique), Description: types.StringPointerValue(f.Description), Initial: types.StringPointerValue(f.Initial)})
	}
	return m, m.validate()
}

func emptyValidation(raw json.RawMessage) bool { return len(raw) == 0 || string(raw) == "null" }
