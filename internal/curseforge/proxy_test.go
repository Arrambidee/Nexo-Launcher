package curseforge

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProxySendsNoKey(t *testing.T) {
	var gotKey, gotPath, gotMethod string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey, gotPath, gotMethod = r.Header.Get("x-api-key"), r.URL.Path, r.Method
		_, _ = io.Copy(io.Discard, r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"id":5,"name":"X"}}`))
	}))
	defer srv.Close()
	// httptest gives http://127.0.0.1:port, which NewProxy accepts for local testing.
	c := NewProxy(srv.URL + "/v1/")
	if c == nil {
		t.Fatal("nil client")
	}
	m, err := c.GetMod(context.Background(), 5)
	if err != nil || m.Name != "X" {
		t.Fatalf("%v %v", m, err)
	}
	if gotKey != "" || gotPath != "/v1/mods/5" || gotMethod != "GET" {
		t.Fatalf("key %q path %q method %q", gotKey, gotPath, gotMethod)
	}
	if _, err := c.GetMods(context.Background(), []int{5}); err == nil || gotKey != "" || gotMethod != "POST" {
		// the fake answers a single object, so decoding the list fails; only the request matters
		if gotKey != "" || gotMethod != "POST" {
			t.Fatalf("post: key %q method %q", gotKey, gotMethod)
		}
	}
}

func TestNewProxyRejectsPlainHTTP(t *testing.T) {
	if NewProxy("http://example.com") != nil || NewProxy("") != nil {
		t.Fatal("plain http or empty must be refused")
	}
	if c := NewProxy("https://x.workers.dev/v1/"); c == nil || c.Base != "https://x.workers.dev/v1" {
		t.Fatalf("%+v", c)
	}
}
