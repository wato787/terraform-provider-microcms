// Package phase0 probes the minimal text schema before choosing a Terraform model.
package phase0

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
)

type metadata struct {
	Name     string `json:"name"`
	Endpoint string `json:"endpoint"`
	Type     string `json:"type"`
}
type listing struct {
	APIs []metadata `json:"apis"`
}
type field struct {
	ID          string          `json:"fieldId"`
	Name        string          `json:"name"`
	Kind        string          `json:"kind"`
	Required    bool            `json:"required,omitempty"`
	Unique      bool            `json:"isUnique,omitempty"`
	Description *string         `json:"description,omitempty"`
	Initial     *string         `json:"initialValue,omitempty"`
	Size        json.RawMessage `json:"textSizeLimitValidation,omitempty"`
	Pattern     json.RawMessage `json:"patternMatchValidation,omitempty"`
}
type schema struct {
	Fields []field           `json:"apiFields"`
	Custom []json.RawMessage `json:"customFields"`
}
type definition struct {
	metadata
	schema
}

func decode(data []byte, out any) error {
	if !json.Valid(data) {
		return fmt.Errorf("invalid JSON")
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	return d.Decode(out)
}

func (s *schema) normalize() error {
	if len(s.Fields) == 0 || len(s.Custom) > 0 {
		return fmt.Errorf("expected text fields only")
	}
	s.Custom = []json.RawMessage{}
	seen := map[string]bool{}
	for i := range s.Fields {
		f := &s.Fields[i]
		if f.Kind != "text" || f.ID == "" || f.Name == "" || seen[f.ID] {
			return fmt.Errorf("unsupported or invalid field at index %d", i)
		}
		seen[f.ID] = true
		if string(f.Size) == "null" {
			f.Size = nil
		}
		if string(f.Pattern) == "null" {
			f.Pattern = nil
		}
		if f.Size != nil || f.Pattern != nil {
			return fmt.Errorf("validation outside probe scope")
		}
	}
	return nil
}

func restore(all listing, endpoint string, s schema) (definition, error) {
	if err := s.normalize(); err != nil {
		return definition{}, err
	}
	var matches []metadata
	for _, m := range all.APIs {
		if m.Endpoint == endpoint {
			matches = append(matches, m)
		}
	}
	if len(matches) != 1 || matches[0].Name == "" || (matches[0].Type != "list" && matches[0].Type != "object") {
		return definition{}, fmt.Errorf("missing or ambiguous API metadata")
	}
	return definition{matches[0], s}, nil
}

func TestRoundTrip(t *testing.T) {
	const listJSON = `{"apis":[{"endpoint":"other","name":"Other","type":"object"},{"endpoint":"notes","name":"Notes","type":"list"}]}`
	const detail = `{"apiFields":[{"name":"Title","fieldId":"title","kind":"text","description":null,"required":false,"isUnique":false,"initialValue":null,"patternMatchValidation":null,"textSizeLimitValidation":null}],"customFields":[]}`
	const request = `{"name":"Notes","endpoint":"notes","type":"list","apiFields":[{"fieldId":"title","name":"Title","kind":"text"}],"customFields":[]}`
	var all listing
	var s schema
	if err := decode([]byte(listJSON), &all); err != nil {
		t.Fatal(err)
	}
	if err := decode([]byte(detail), &s); err != nil {
		t.Fatal(err)
	}
	got, err := restore(all, "notes", s)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(got)
	if err != nil || string(data) != request {
		t.Fatalf("request %s, err %v", data, err)
	}
	if _, err := restore(all, "missing", s); err == nil {
		t.Fatal("missing metadata accepted")
	}
}

func TestUpdate(t *testing.T) {
	const response = `{"name":"Notes","endpoint":"notes","type":"list","apiFields":[{"fieldId":"title","kind":"text","name":"Title","required":true,"initialValue":""},{"fieldId":"body","kind":"text","name":"Body","isUnique":true}],"customFields":[]}`
	var got definition
	if err := decode([]byte(response), &got); err != nil {
		t.Fatal(err)
	}
	if err := got.normalize(); err != nil {
		t.Fatal(err)
	}
	empty := ""
	want := definition{metadata{"Notes", "notes", "list"}, schema{[]field{{ID: "title", Kind: "text", Name: "Title", Required: true, Initial: &empty}, {ID: "body", Kind: "text", Name: "Body", Unique: true}}, []json.RawMessage{}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatal("lost order, settings, or empty string")
	}
}

func TestRejectLossyConversion(t *testing.T) {
	for _, input := range []string{
		`{"apiFields":[{"fieldId":"a","name":"A","kind":"text","future":true}]}`,
		`{"apiFields":[{"fieldId":"a","name":"A","kind":"media"}]}`,
		`{"apiFields":[{"fieldId":"a","name":"A","kind":"text"}],"customFields":[{}]}`,
		`{"apiFields":[{"fieldId":"a","name":"A","kind":"text","patternMatchValidation":{}}]}`,
		`{"apiFields":[]}`,
	} {
		var s schema
		if decode([]byte(input), &s) == nil && s.normalize() == nil {
			t.Errorf("accepted %s", input)
		}
	}
}
