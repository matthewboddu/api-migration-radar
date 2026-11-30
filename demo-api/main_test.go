package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestRoutes checks each URL gives the right status and body.
func TestRoutes(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantBody   string // a piece of text the body must contain
	}{
		{"v1 list", "GET", "/v1/invoices", 200, `"amount":120.5`},
		{"v1 one invoice", "GET", "/v1/invoices/inv-2", 200, `"customer":"globex"`},
		{"v1 missing invoice", "GET", "/v1/invoices/nope", 404, "invoice not found"},
		{"v2 list", "GET", "/v2/invoices", 200, `"amountCents":12050`},
		{"v2 one invoice", "GET", "/v2/invoices/inv-1", 200, `"currency":"CHF"`},
		{"v2 missing invoice", "GET", "/v2/invoices/nope", 404, "invoice not found"},
		{"health check", "GET", "/healthz", 200, `"status":"ok"`},
		{"wrong method", "POST", "/v1/invoices", 405, ""},
		{"unknown path", "GET", "/v3/invoices", 404, ""},
	}

	mux := newMux()

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if !strings.Contains(rec.Body.String(), tc.wantBody) {
				t.Errorf("body = %q, want it to contain %q", rec.Body.String(), tc.wantBody)
			}
		})
	}
}

// TestJSONHeader checks that answers are sent as JSON.
func TestJSONHeader(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/v2/invoices", nil)
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, req)

	got := rec.Header().Get("Content-Type")
	if got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
}
