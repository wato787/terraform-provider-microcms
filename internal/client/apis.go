package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
)

type API struct {
	Name     string `json:"name"`
	Endpoint string `json:"endpoint"`
	Type     string `json:"type"`
}

// Keep kind-specific properties intact until the resource maps them to HCL.
type Schema struct {
	Fields       []json.RawMessage `json:"apiFields"`
	CustomFields []json.RawMessage `json:"customFields"`
}
type Definition struct {
	API
	Schema
}

var endpointPattern = regexp.MustCompile(`^[a-z0-9_-]{3,32}$`)

func (a API) valid() bool {
	return a.Name != "" && endpointPattern.MatchString(a.Endpoint) && (a.Type == "list" || a.Type == "object")
}
func (s Schema) valid() bool {
	if len(s.Fields) == 0 {
		return false
	}
	for _, group := range [][]json.RawMessage{s.Fields, s.CustomFields} {
		for _, raw := range group {
			var obj map[string]json.RawMessage
			if json.Unmarshal(raw, &obj) != nil || len(obj) == 0 {
				return false
			}
		}
	}
	return true
}

func (c *Client) ListAPIs(ctx context.Context) ([]API, error) {
	var result struct {
		APIs []API `json:"apis"`
	}
	if err := c.request(ctx, http.MethodGet, "", nil, &result); err != nil {
		return nil, err
	}
	if result.APIs == nil {
		return nil, errors.New("missing microCMS API list")
	}
	for _, a := range result.APIs {
		if !a.valid() {
			return nil, errors.New("invalid microCMS API metadata")
		}
	}
	return result.APIs, nil
}

func (c *Client) GetSchema(ctx context.Context, endpoint string) (Schema, error) {
	if !endpointPattern.MatchString(endpoint) {
		return Schema{}, errors.New("invalid microCMS endpoint")
	}
	var raw json.RawMessage
	if err := c.request(ctx, http.MethodGet, "/"+endpoint, nil, &raw); err != nil {
		return Schema{}, err
	}
	// A missing array or unrecognized top-level setting could be lost on PUT.
	var s Schema
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&s) != nil || s.CustomFields == nil || !s.valid() {
		return Schema{}, errors.New("invalid microCMS schema response")
	}
	return s, nil
}

func (c *Client) CreateAPI(ctx context.Context, d Definition) (Definition, error) {
	return c.write(ctx, http.MethodPost, "", d)
}

// UpdateAPI replaces the entire schema. For renames use the old endpoint in the path.
func (c *Client) UpdateAPI(ctx context.Context, oldEndpoint string, d Definition) (Definition, error) {
	if !endpointPattern.MatchString(oldEndpoint) {
		return Definition{}, errors.New("invalid microCMS endpoint")
	}
	return c.write(ctx, http.MethodPut, "/"+oldEndpoint, d)
}
func (c *Client) write(ctx context.Context, method, suffix string, d Definition) (Definition, error) {
	if !d.API.valid() || !d.Schema.valid() {
		return Definition{}, errors.New("invalid microCMS definition")
	}
	if d.CustomFields == nil {
		d.CustomFields = []json.RawMessage{}
	}
	var result Definition
	if err := c.request(ctx, method, suffix, d, &result); err != nil {
		return Definition{}, err
	}
	if !result.API.valid() || result.Endpoint != d.Endpoint || result.Type != d.Type || !result.Schema.valid() {
		return Definition{}, errors.New("unexpected microCMS write response; check remote state before retrying")
	}
	return result, nil
}
