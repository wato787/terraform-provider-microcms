//go:build live

package phase0

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"reflect"
	"regexp"
	"testing"
	"time"
)

// TestLive creates one disposable API. It never adopts an existing endpoint.
func TestLive(t *testing.T) {
	service, key := os.Getenv("MICROCMS_SERVICE_ID"), os.Getenv("MICROCMS_API_KEY")
	if os.Getenv("MICROCMS_CREATE_TEST_API") != "1" {
		t.Skip("creation disabled")
	}
	if !regexp.MustCompile(`^[a-z0-9-]+$`).MatchString(service) || key == "" {
		t.Fatal("check MICROCMS_SERVICE_ID and MICROCMS_API_KEY")
	}
	client := http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	call := func(method, path string, in, out any) {
		t.Helper()
		var body bytes.Buffer
		if in != nil {
			if err := json.NewEncoder(&body).Encode(in); err != nil {
				t.Fatal(err)
			}
		}
		req, err := http.NewRequest(method, "https://"+service+".microcms-management.io/api/v1/apis"+path, &body)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-MICROCMS-API-KEY", key)
		if in != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("%s %s transport failure", method, path)
		}
		defer resp.Body.Close()
		if resp.StatusCode/100 != 2 {
			t.Fatalf("%s %s HTTP %d", method, path, resp.StatusCode)
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		if err != nil {
			t.Fatal(err)
		}
		if err := decode(data, out); err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
	}
	id := fmt.Sprintf("tfprobe-%x", randBytes())
	t.Logf("Check for %s and remove it manually after this test", id)
	want := definition{metadata{"Terraform probe", id, "list"}, schema{[]field{{ID: "title", Kind: "text", Name: "Title"}}, []json.RawMessage{}}}
	read := func() {
		t.Helper()
		var all listing
		var s schema
		call("GET", "", nil, &all)
		call("GET", "/"+id, nil, &s)
		got, err := restore(all, id, s)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatal("GET differs from intended definition")
		}
	}
	write := func(method, path string) {
		t.Helper()
		var got definition
		call(method, path, want, &got)
		if err := got.normalize(); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%s response differs from intended definition", method)
		}
	}
	write("POST", "")
	read()
	want.Fields = append(want.Fields, field{ID: "summary", Name: "Summary", Kind: "text"})
	write("PUT", "/"+id)
	read()
}

func randBytes() []byte {
	b := make([]byte, 8)
	rand.Read(b)
	return b
}
