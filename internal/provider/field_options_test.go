package provider

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func exampleField(kind, options string) fieldModel {
	f := sample().Fields[0]
	f.Kind = types.StringValue(kind)
	f.ID = types.StringValue("test" + kind)
	if options != "" {
		f.Options = types.StringValue(options)
	}
	return f
}

func TestAllKindsRoundTrip(t *testing.T) {
	m := sample()
	m.Custom = []customModel{{ID: types.StringValue("card"), Name: types.StringValue("Card"), Columns: [][]string{{"testtext"}, {"testmedia"}}, Fields: []fieldModel{exampleField("text", ""), exampleField("media", "")}}}
	cases := map[string]string{
		"text":         `{"patternMatchValidation":{"regexp":{"pattern":"^[a-z]+$","flags":"i"}}}`,
		"textArea":     `{"textSizeLimitValidation":{"textSize":{"min":0,"max":200}}}`,
		"richEditorV2": `{"richEditorV2Options":["bold","link"]}`,
		"media":        `{"imageSizeValidation":{"imageSize":{"width":500}}}`,
		"mediaList":    `{"mediaListLayout":"GRID_3","initialValue":["https://images.microcms-assets.io/assets/demo/image.png"]}`,
		"file":         "",
		"number":       `{"numberSizeLimitValidation":{"numberSize":{"min":-1}},"initialValue":0.5}`,
		"boolean":      `{"initialValue":true}`,
		"date":         `{"dateFormat":true}`,
		"select":       `{"multipleSelect":true,"selectItems":[{"id":"category01","value":"News"}],"initialValue":["category01"]}`,
		"relation":     `{"listViewFieldId":"title"}`,
		"relationList": `{"relationListCountLimitValidation":{"relationListCount":{"max":3}}}`,
		"iframe":       `{"iframeUrl":"https://example.org/"}`,
		"custom":       `{"customFieldId":"card"}`,
		"repeater":     `{"customFieldIds":["card"],"repeaterCountLimitValidation":{"repeatCount":{"min":1}}}`,
	}
	if len(cases) != len(optionKeys) {
		t.Fatal("missing kind coverage")
	}
	for kind, opts := range cases {
		f := exampleField(kind, opts)
		if kind == "relation" || kind == "relationList" {
			f.Reference = types.StringValue("categories")
		}
		if kind == "file" {
			f.Initial = types.StringValue("https://files.microcms-assets.io/assets/demo/file.pdf")
		}
		m.Fields = append(m.Fields, f)
	}
	d, err := m.definition()
	if err != nil {
		t.Fatal(err)
	}
	got, err := fromDefinition(d)
	if err != nil {
		t.Fatal(err)
	}
	preserveOptions(&got, m)
	if !reflect.DeepEqual(m, got) {
		t.Fatal("field settings changed")
	}
	state := asState(t, got)
	var restored apiModel
	if diags := state.Get(t.Context(), &restored); diags.HasError() || !reflect.DeepEqual(restored, m) {
		t.Fatal("state round trip", diags)
	}
}

func TestOptionErrors(t *testing.T) {
	for _, tc := range [][2]string{
		{"text", `{"fieldId":"other"}`}, {"text", `{"textSizeLimitValidation":{"textSize":{"min":3,"max":1}}}`},
		{"text", `{"patternMatchValidation":{"regexp":{"pattern":"["}}}`},
		{"number", `{"initialValue":"42"}`}, {"boolean", `{"initialValue":0}`},
		{"richEditorV2", `{"richEditorV2Options":["bold","bold"]}`},
		{"select", `{"selectItems":[{"value":"x"}],"multipleSelect":false}`},
		{"select", `{"selectItems":[],"multipleSelect":false,"initialValue":["other"]}`},
		{"media", `{"imageSizeValidation":{"imageSize":{"width":0}}}`},
		{"relation", ""}, {"iframe", `{"iframeUrl":"javascript:alert(1)"}`},
		{"custom", `{"customFieldId":"missing"}`}, {"repeater", `{"customFieldIds":[]}`},
		{"file", `{"future":null}`}, {"mediaList", `[]`},
	} {
		m := sample()
		m.Fields = []fieldModel{exampleField(tc[0], tc[1])}
		if m.validate() == nil {
			t.Errorf("accepted invalid %s options: %s", tc[0], tc[1])
		}
	}
}
func TestColumns(t *testing.T) {
	c := customModel{Fields: []fieldModel{exampleField("media", "")}}
	for _, cols := range [][][]string{nil, {{"testmedia", "testmedia"}}, {{"missing"}}, {{"testmedia"}, {}, {}}} {
		c.Columns = cols
		if checkColumns(c) == nil {
			t.Error("accepted invalid layout", cols)
		}
	}
}
func TestRemoteDefaultsAndDrift(t *testing.T) {
	m := sample()
	m.Fields = []fieldModel{exampleField("mediaList", `{"mediaListLayout":"HORIZONTAL_SCROLL"}`)}
	d, err := m.definition()
	if err != nil {
		t.Fatal(err)
	}
	d.Fields[0] = json.RawMessage(`{"fieldId":"testmediaList","name":"Title","kind":"mediaList","required":true,"initialValue":[],"imageSizeValidation":null,"mediaListLayout":"HORIZONTAL_SCROLL"}`)
	got, err := fromDefinition(d)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Fields[0].Options.IsNull() {
		t.Fatal("API defaults leaked into imported configuration")
	}
	preserveOptions(&got, m)
	if !reflect.DeepEqual(got, m) {
		t.Fatal("lost explicit default")
	}
	got.Fields[0].Options = types.StringValue(`{"mediaListLayout":"GRID_4"}`)
	preserveOptions(&got, m)
	if reflect.DeepEqual(got, m) {
		t.Fatal("masked remote change")
	}
}
