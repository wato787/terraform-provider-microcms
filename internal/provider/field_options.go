package provider

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Common attributes are handled separately. Never pass unknown keys through a PUT.
var optionKeys = map[string]string{
	"text":         "patternMatchValidation textSizeLimitValidation",
	"textArea":     "patternMatchValidation textSizeLimitValidation",
	"richEditorV2": "richEditorV2Options richEditorV2ColorList richEditorV2HideColorPicker richEditorV2FontSizeList customClassList",
	"media":        "imageSizeValidation",
	"mediaList":    "imageSizeValidation mediaListLayout initialValue",
	"file":         "",
	"date":         "dateFormat",
	"number":       "numberSizeLimitValidation initialValue",
	"boolean":      "initialValue",
	"select":       "selectItems multipleSelect initialValue",
	"relation":     "listViewFieldId",
	"relationList": "listViewFieldId relationListCountLimitValidation",
	"iframe":       "iframeUrl",
	"custom":       "customFieldId listViewFieldId",
	"repeater":     "customFieldIds repeaterCountLimitValidation",
}
var selectID = regexp.MustCompile(`^[a-zA-Z0-9_-]{10}$`)

func stringInitial(kind string) bool {
	return slices.Contains([]string{"text", "textArea", "media", "file", "date"}, kind)
}

func parseOptions(v types.String) (map[string]any, error) {
	opts := map[string]any{}
	if !v.IsNull() {
		raw := []byte(v.ValueString())
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		if !json.Valid(raw) || dec.Decode(&opts) != nil || opts == nil {
			return nil, errors.New("options_json must be a JSON object")
		}
	}
	return opts, nil
}

func (f fieldModel) properties(ids map[string]bool) (map[string]any, error) {
	kind := f.Kind.ValueString()
	keys, ok := optionKeys[kind]
	if !ok {
		return nil, errors.New("unsupported field kind")
	}
	opts, err := parseOptions(f.Options)
	if err != nil {
		return nil, err
	}
	for k := range opts {
		if !slices.Contains(strings.Fields(keys), k) {
			return nil, fmt.Errorf("unsupported option %q for %s", k, kind)
		}
	}
	if err := checkOptions(kind, opts); err != nil {
		return nil, err
	}
	if f.Unique.ValueBool() && kind != "text" {
		return nil, errors.New("is_unique requires text")
	}
	if !f.Initial.IsNull() && !stringInitial(kind) {
		return nil, errors.New("initial_value only accepts string defaults; use options_json for typed defaults")
	}
	if kind == "relation" || kind == "relationList" {
		if !endpointRE.MatchString(f.Reference.ValueString()) {
			return nil, errors.New("reference must be a target endpoint")
		}
		opts["referencedApiEndpoint"] = f.Reference.ValueString()
	} else if !f.Reference.IsNull() {
		return nil, errors.New("reference requires relation or relationList")
	}
	switch kind {
	case "iframe":
		raw, _ := opts["iframeUrl"].(string)
		u, err := url.Parse(raw)
		if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
			return nil, errors.New("iframeUrl must be an HTTP(S) URL")
		}
	case "select":
		items, ok := opts["selectItems"].([]any)
		_, multi := opts["multipleSelect"].(bool)
		if !ok || !multi {
			return nil, errors.New("select requires selectItems and multipleSelect")
		}
		seen := map[string]bool{}
		for _, item := range items {
			obj, _ := item.(map[string]any)
			id, _ := obj["id"].(string)
			_, hasValue := obj["value"].(string)
			if !selectID.MatchString(id) || seen[id] || !hasValue {
				return nil, errors.New("each select item needs a unique stable 10-character id and string value")
			}
			seen[id] = true
		}
		if values, ok := opts["initialValue"].([]any); ok {
			if len(values) == 0 || (!opts["multipleSelect"].(bool) && len(values) > 1) {
				return nil, errors.New("invalid select initialValue count")
			}
			used := map[string]bool{}
			for _, v := range values {
				id := v.(string)
				if used[id] || (!seen[id] && id != "DEFAULT") {
					return nil, errors.New("invalid select initialValue ID")
				}
				used[id] = true
			}
		}
	case "custom", "repeater":
		refs := []any{opts["customFieldId"]}
		if kind == "repeater" {
			refs, _ = opts["customFieldIds"].([]any)
		}
		if len(refs) == 0 {
			return nil, errors.New("customFieldIds must not be empty")
		}
		seen := map[string]bool{}
		for _, ref := range refs {
			id, _ := ref.(string)
			if !validID(id) || seen[id] || (ids != nil && !ids[id]) {
				return nil, errors.New("missing or duplicate custom field reference")
			}
			seen[id] = true
		}
	}
	return opts, nil
}

func encodeFields(fields []fieldModel) ([]json.RawMessage, error) {
	var out []json.RawMessage
	for _, f := range fields {
		if f.Options.IsUnknown() || f.Reference.IsUnknown() || f.Required.IsUnknown() || f.Unique.IsUnknown() || f.Initial.IsUnknown() || f.Description.IsUnknown() || f.ID.IsUnknown() || f.Name.IsUnknown() || f.Kind.IsUnknown() {
			return nil, errors.New("field values must be known before applying")
		}
		p, err := f.properties(nil)
		if err != nil {
			return nil, err
		}
		p["fieldId"] = f.ID.ValueString()
		p["name"] = f.Name.ValueString()
		p["kind"] = f.Kind.ValueString()
		p["required"] = f.Required.ValueBool()
		if f.Kind.ValueString() == "text" {
			p["isUnique"] = f.Unique.ValueBool()
		}
		if !f.Description.IsNull() {
			p["description"] = f.Description.ValueString()
		}
		if !f.Initial.IsNull() {
			p["initialValue"] = f.Initial.ValueString()
		}
		raw, err := json.Marshal(p)
		if err != nil {
			return nil, err
		}
		out = append(out, raw)
	}
	return out, nil
}

func decodeFields(fields []json.RawMessage) ([]fieldModel, error) {
	var result []fieldModel
	for i, raw := range fields {
		var base struct {
			ID          string  `json:"fieldId"`
			Name        string  `json:"name"`
			Kind        string  `json:"kind"`
			Required    bool    `json:"required"`
			Unique      bool    `json:"isUnique"`
			Description *string `json:"description"`
			Reference   *string `json:"referencedApiEndpoint"`
		}
		if json.Unmarshal(raw, &base) != nil {
			return nil, fmt.Errorf("invalid field[%d]", i)
		}
		f := fieldModel{ID: types.StringValue(base.ID), Name: types.StringValue(base.Name), Kind: types.StringValue(base.Kind), Required: types.BoolValue(base.Required), Unique: types.BoolValue(base.Unique), Description: types.StringPointerValue(base.Description), Reference: types.StringPointerValue(base.Reference)}
		opts, err := parseOptions(types.StringValue(string(raw)))
		if err != nil {
			return nil, err
		}
		for _, key := range []string{"fieldId", "name", "kind", "description", "required", "isUnique", "referencedApiEndpoint"} {
			delete(opts, key)
		}
		if stringInitial(base.Kind) {
			if v := opts["initialValue"]; v != nil {
				str, ok := v.(string)
				if !ok {
					return nil, errors.New("expected string initialValue")
				}
				f.Initial = types.StringValue(str)
			}
			delete(opts, "initialValue")
		}
		normalize(base.Kind, opts)
		if len(opts) > 0 {
			data, err := json.Marshal(opts)
			if err != nil {
				return nil, err
			}
			f.Options = types.StringValue(string(data))
		}
		result = append(result, f)
	}
	return result, nil
}

var toolbar = strings.Fields("headerOne headerTwo headerThree headerFour headerFive paragraph bold italic underline strike code blockquote codeBlock listBullet listOrdered link image file table horizontalRule oembedly textAlign customClass color size")

func normalize(kind string, p map[string]any) {
	for k, v := range p {
		if !slices.Contains(strings.Fields(optionKeys[kind]), k) {
			continue
		}
		if v == nil {
			delete(p, k)
			continue
		}
		if inner := validationKeys[k]; inner != "" {
			wrapper, _ := v.(map[string]any)
			bounds, _ := wrapper[inner].(map[string]any)
			for name, value := range bounds {
				if value == nil {
					delete(bounds, name)
				}
			}
		}
		switch k {
		case "richEditorV2Options":
			items, _ := v.([]any)
			if len(items) == len(toolbar) {
				all := true
				for _, name := range toolbar {
					if !slices.Contains(items, any(name)) {
						all = false
						break
					}
				}
				if all {
					delete(p, k)
				}
			}
		case "customClassList", "richEditorV2ColorList", "richEditorV2FontSizeList":
			if reflect.DeepEqual(v, []any{}) {
				delete(p, k)
			}
		case "dateFormat", "richEditorV2HideColorPicker":
			if v == false {
				delete(p, k)
			}
		case "listViewFieldId":
			if v == "DEFAULT" {
				delete(p, k)
			}
		case "mediaListLayout":
			if v == "HORIZONTAL_SCROLL" {
				delete(p, k)
			}
		case "initialValue":
			if (kind == "boolean" && v == false) || (kind == "select" && reflect.DeepEqual(v, []any{"DEFAULT"})) || (kind == "mediaList" && reflect.DeepEqual(v, []any{})) {
				delete(p, k)
			}
		}
	}
}

// Keep configured formatting and explicitly specified API defaults, never real drift.
func preserveOptions(actual *apiModel, prior apiModel) {
	preserve := func(got, want []fieldModel) {
		for i := range got {
			if i >= len(want) || !got[i].ID.Equal(want[i].ID) || !got[i].Kind.Equal(want[i].Kind) {
				continue
			}
			a, err := parseOptions(got[i].Options)
			if err != nil {
				continue
			}
			b, err := parseOptions(want[i].Options)
			if err != nil {
				continue
			}
			normalize(got[i].Kind.ValueString(), b)
			if reflect.DeepEqual(a, b) {
				got[i].Options = want[i].Options
			}
		}
	}
	preserve(actual.Fields, prior.Fields)
	for i, c := range actual.Custom {
		if i < len(prior.Custom) && c.ID.Equal(prior.Custom[i].ID) {
			preserve(c.Fields, prior.Custom[i].Fields)
		}
	}
}
