package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestProxyForwards checks that a call reaches the real API
// and the answer comes back unchanged.
func TestProxyForwards(t *testing.T) {
	// A fake "real API" that tells us which path it got.
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
		io.WriteString(w, "got "+r.Method+" "+r.URL.Path)
	}))
	defer api.Close()

	proxy, err := newProxy(api.URL)
	if err != nil {
		t.Fatalf("newProxy: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/v1/invoices/inv-1", nil)
	rec := httptest.NewRecorder()
	proxy.ServeHTTP(rec, req)

	if rec.Code != http.StatusTeapot {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusTeapot)
	}
	want := "got GET /v1/invoices/inv-1"
	if rec.Body.String() != want {
		t.Errorf("body = %q, want %q", rec.Body.String(), want)
	}
}

// TestProxyBadTarget checks that a broken address gives an error.
func TestProxyBadTarget(t *testing.T) {
	_, err := newProxy("://no-scheme")
	if err == nil {
		t.Error("want an error for a bad address, got nil")
	}
}