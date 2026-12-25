package client

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

func TestRateLimit(t *testing.T) {
	for _, tc := range []struct {
		method              string
		successAt, expected int
	}{
		{"GET", 2, 2}, {"GET", 4, 3}, {"PUT", 2, 1}, {"POST", 2, 1},
	} {
		attempts := 0
		c := mock(t, func(*http.Request) (*http.Response, error) {
			attempts++
			if attempts == tc.successAt {
				return response(200, "{}")
			}
			r, _ := response(429, "")
			r.Header.Set("Retry-After", "0")
			return r, nil
		})
		var result any
		err := c.request(t.Context(), tc.method, "", nil, &result)
		if attempts != tc.expected || (err == nil) != (attempts == tc.successAt) {
			t.Fatalf("%s: %d attempts, err %v", tc.method, attempts, err)
		}
	}
}
func TestRetryDelay(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	for h, d := range map[string]time.Duration{"": 2 * time.Second, "invalid": 2 * time.Second, "13": 13 * time.Second, now.Add(3 * time.Second).Format(http.TimeFormat): 3 * time.Second} {
		if retryDelay(h, 1, now) != d {
			t.Errorf("unexpected retry delay for %q", h)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	c := mock(t, func(*http.Request) (*http.Response, error) { cancel(); return response(429, "") })
	if _, err := c.ListAPIs(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestIncompleteSchema(t *testing.T) {
	for _, raw := range []string{
		`{"apiFields":[{"fieldId":"title"}]}`,
		`{"apiFields":[{"fieldId":"title"}],"customFields":null}`,
		`{"apiFields":[{"fieldId":"title"}],"customFields":[],"futureSetting":true}`,
	} {
		c := mock(t, func(*http.Request) (*http.Response, error) { return response(200, raw) })
		if _, err := c.GetSchema(t.Context(), "notes"); err == nil {
			t.Error("accepted incomplete or unsupported schema")
		}
	}
}
