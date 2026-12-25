//go:build live

package client

import (
	"os"
	"testing"
)

// TestLiveReadOnly checks authentication without modifying any API.
func TestLiveReadOnly(t *testing.T) {
	c, err := New(os.Getenv("MICROCMS_SERVICE_ID"), os.Getenv("MICROCMS_API_KEY"))
	if err != nil {
		t.Fatal(err)
	}
	apis, err := c.ListAPIs(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("API list OK (%d APIs)", len(apis))
	if len(apis) > 0 {
		if _, err := c.GetSchema(t.Context(), apis[0].Endpoint); err != nil {
			t.Fatal(err)
		}
		t.Log("schema read OK")
	}
}
