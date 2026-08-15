package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServeHealth_ReturnsOKBody(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	ServeHealth(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d, want 200", rec.Code)
	}
	if rec.Body.String() != "OK" {
		t.Fatalf("body=%q, want OK", rec.Body.String())
	}
}
