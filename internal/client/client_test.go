package client

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func mock(t *testing.T, handler transport) *Client {
	t.Helper()
	c, err := New("test-service", "fake-secret")
	if err != nil {
		t.Fatal(err)
	}
	h := *c.http
	h.Transport = handler
	c.http = &h
	return c
}
func response(code int, body string) (*http.Response, error) {
	return &http.Response{StatusCode: code, Header: http.Header{"Retry-After": {"5"}, "Location": {"https://example.org/"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func TestOperations(t *testing.T) {
	const fields = `[{"fieldId":"title","name":"Title","kind":"text","extra":{"value":true}}]`
	const schema = `{"apiFields":` + fields + `,"customFields":[]}`
	const metadata = `{"name":"Notes","endpoint":"notes","type":"list"}`
	const definition = `{"name":"Notes","endpoint":"notes","type":"list","apiFields":` + fields + `,"customFields":[]}`
	ctx := context.Background()
	calls := 0
	c := mock(t, func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Scheme != "https" || r.URL.Host != "test-service.microcms-management.io" || r.Header.Get("X-MICROCMS-API-KEY") != "fake-secret" {
			t.Fatal("invalid URL or authentication")
		}
		switch r.Method + " " + r.URL.RequestURI() {
		case "GET /api/v1/apis":
			return response(200, `{"apis":[`+metadata+`]}`)
		case "GET /api/v1/apis/notes":
			return response(200, schema)
		case "POST /api/v1/apis", "PUT /api/v1/apis/previous":
			body, err := io.ReadAll(r.Body)
			if err != nil || r.Header.Get("Content-Type") != "application/json" || strings.TrimSpace(string(body)) != definition {
				t.Fatal("unexpected write payload")
			}
			return response(200, definition)
		default:
			t.Fatal("unexpected request")
			return nil, nil
		}
	})
	list, err := c.ListAPIs(ctx)
	if err != nil || len(list) != 1 || list[0].Endpoint != "notes" {
		t.Fatal("list", err)
	}
	s, err := c.GetSchema(ctx, "notes")
	if err != nil {
		t.Fatal(err)
	}
	d := Definition{list[0], s}
	d.CustomFields = nil
	created, err := c.CreateAPI(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	updated, err := c.UpdateAPI(ctx, "previous", created)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(updated.Fields)
	if calls != 4 || string(raw) != fields {
		t.Fatal("lost field properties or unexpected retries")
	}
}

func TestFailure(t *testing.T) {
	for _, code := range []int{302, 400, 401, 403, 404, 409, 429, 500, 503} {
		calls := 0
		c := mock(t, func(*http.Request) (*http.Response, error) { calls++; return response(code, "fake-secret") })
		_, err := c.ListAPIs(context.Background())
		var apiErr *HTTPError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != code || apiErr.RetryAfter != "5" || strings.Contains(err.Error(), "fake-secret") || calls != 1 {
			t.Errorf("unexpected handling for %d", code)
		}
	}
}
func TestInvalidInput(t *testing.T) {
	if _, err := New("bad.host", "fake"); err == nil {
		t.Fatal("accepted host")
	}
	if _, err := New("test", "bad\nkey"); err == nil {
		t.Fatal("accepted key")
	}
	c := mock(t, func(*http.Request) (*http.Response, error) { t.Fatal("unexpected request"); return nil, nil })
	ctx := context.Background()
	if _, err := c.GetSchema(ctx, "../other"); err == nil {
		t.Fatal("invalid path")
	}
	if _, err := c.UpdateAPI(ctx, "notes", Definition{}); err == nil {
		t.Fatal("empty definition")
	}
}
func TestInvalidResponse(t *testing.T) {
	for _, body := range []string{"", "null", "{}", `{"apis":[]}{}`, `{"apis":[{}]}`} {
		c := mock(t, func(*http.Request) (*http.Response, error) { return response(200, body) })
		if _, err := c.ListAPIs(context.Background()); err == nil {
			t.Error("accepted malformed list")
		}
	}
}
func TestTimeout(t *testing.T) {
	c := mock(t, func(*http.Request) (*http.Response, error) { return nil, context.DeadlineExceeded })
	if _, err := c.ListAPIs(context.Background()); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}
