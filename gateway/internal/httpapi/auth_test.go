package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPaymentIntentRequiresMerchantAPIKey(t *testing.T) {
	handler := New(nil, "0123456789abcdef0123456789abcdef")
	req := httptest.NewRequest(http.MethodPost, "/v1/payment-intents", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestLivenessDoesNotRequireDatabaseOrAPIKey(t *testing.T) {
	handler := New(nil, "0123456789abcdef0123456789abcdef")
	req := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusOK)
	}
}
