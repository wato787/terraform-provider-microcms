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
	Name     types.String  `tfsdk:"name"`
	Endpoint types.String  `tfsdk:"endpoint"`
	Type     types.String  `tfsdk:"type"`
	Custom   []customModel `tfsdk:"custom_field"`
	Fields   []fieldModel  `tfsdk:"field"`
}

type fieldModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Kind        types.String `tfsdk:"kind"`
	Required    types.Bool   `tfsdk:"required"`
	Unique      types.Bool   `tfsdk:"is_unique"`
	Description types.String `tfsdk:"description"`
	Reference   types.String `tfsdk:"reference"`
	Options     types.String `tfsdk:"options_json"`
	Initial     types.String `tfsdk:"initial_value"`
}

type customModel struct {
	ID      types.String `tfsdk:"id"`
	Name    types.String `tfsdk:"name"`
	Columns [][]string   `tfsdk:"columns"`
	Fields  []fieldModel `tfsdk:"field"`
}
type customWire struct {
	ID      string            `json:"fieldId"`
	Name    string            `json:"name"`
	Columns [][]string        `json:"fieldOrderByColumn"`
	Fields  []json.RawMessage `json:"fields"`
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
	if len(m.Custom) > 99 {
		return errors.New("at most 99 custom fields are supported")
	}
	ids := map[string]bool{}
	for _, c := range m.Custom {
		if c.ID.IsUnknown() {
			continue
		}
		id := c.ID.ValueString()
		if !validID(id) || ids[id] {
			return errors.New("invalid or duplicate custom field ID")
		}
		ids[id] = true
	}
	for _, c := range m.Custom {
		if !c.Name.IsUnknown() && (strings.TrimSpace(c.Name.ValueString()) == "" || utf8.RuneCountInString(c.Name.ValueString()) > 300) {
			return errors.New("invalid custom field name")
		}
		if err := validateFields(c.Fields, ids, true); err != nil {
			return err
		}
		if err := checkColumns(c); err != nil {
			return err
		}
	}
	return validateFields(m.Fields, ids, false)
}

func checkColumns(c customModel) error {
	if len(c.Columns) < 1 || len(c.Columns) > 2 {
		return errors.New("columns must specify one or two columns")
	}
	seen := map[string]bool{}
	for _, col := range c.Columns {
		for _, id := range col {
			if seen[id] {
				return errors.New("duplicate field in columns")
			}
			seen[id] = true
		}
	}
	if len(seen) != len(c.Fields) {
		return errors.New("columns must include all custom field members exactly once")
	}
	for _, f := range c.Fields {
		if !f.ID.IsUnknown() && !seen[f.ID.ValueString()] {
			return errors.New("field missing from columns")
		}
	}
	return nil
}

func validID(id string) bool {
	switch strings.ToLower(id) {
	case "id", "createdat", "updatedat", "publishedat", "revisedat", "fieldid":
		return false
	}
	return fieldRE.MatchString(id)
}

func validateFields(fields []fieldModel, ids map[string]bool, nested bool) error {
	if len(fields) == 0 {
		return errors.New("at least one field block is required")
	}
	seen := map[string]bool{}
	unique := 0
	for i, f := range fields {
		if !f.Kind.IsUnknown() {
			if nested && (f.Kind.ValueString() == "custom" || f.Unique.ValueBool()) {
				return errors.New("custom fields cannot contain custom or unique fields")
			}
			if f.Unique.ValueBool() {
				unique++
			}
			if unique > 5 {
				return errors.New("at most five unique fields allowed")
			}
			if !f.Options.IsUnknown() && !f.Reference.IsUnknown() {
				if _, err := f.properties(ids); err != nil {
					return fmt.Errorf("field[%d]: %w", i, err)
				}
			}
		}
		if !f.Name.IsUnknown() && (strings.TrimSpace(f.Name.ValueString()) == "" || utf8.RuneCountInString(f.Name.ValueString()) > 100) {
			return fmt.Errorf("field[%d]: expected a name of 1–100 characters", i)
		}
		if f.ID.IsUnknown() {
			continue
		}
		id := f.ID.ValueString()
		if !validID(id) || seen[id] {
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
	var err error
	d.Fields, err = encodeFields(m.Fields)
	if err != nil {
		return d, err
	}
	for _, c := range m.Custom {
		fields, err := encodeFields(c.Fields)
		if err != nil {
			return d, err
		}
		raw, err := json.Marshal(customWire{c.ID.ValueString(), c.Name.ValueString(), c.Columns, fields})
		if err != nil {
			return d, err
		}
		d.CustomFields = append(d.CustomFields, raw)
	}
	return d, nil
}

func fromDefinition(d client.Definition) (apiModel, error) {
	m := apiModel{Name: types.StringValue(d.Name), Endpoint: types.StringValue(d.Endpoint), Type: types.StringValue(d.Type)}
	var err error
	m.Fields, err = decodeFields(d.Fields)
	if err != nil {
		return m, err
	}
	for _, raw := range d.CustomFields {
		var c customWire
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if dec.Decode(&c) != nil {
			return m, errors.New("unsupported custom field definition")
		}
		fields, err := decodeFields(c.Fields)
		if err != nil {
			return m, err
		}
		m.Custom = append(m.Custom, customModel{types.StringValue(c.ID), types.StringValue(c.Name), c.Columns, fields})
	}
	return m, m.validate()
}
