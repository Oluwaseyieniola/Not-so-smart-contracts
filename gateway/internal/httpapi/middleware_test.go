package httpapi

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
)

func TestRequestIDIsSharedWithDownstreamHandler(t *testing.T) {
	var downstreamID string

	handler := requestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		downstreamID = requestIDFromContext(r.Context())
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	responseID := rec.Header().Get("X-Request-ID")

	if responseID == "" {
		t.Fatal("expected X-Request-ID response header")
	}

	if !regexp.MustCompile(`^[a-f0-9]{32}$`).MatchString(responseID) {
		t.Fatalf("unexpected request ID format: %q", responseID)
	}

	if downstreamID == "" {
		t.Fatal("expected request ID in downstream context")
	}

	if downstreamID != responseID {
		t.Fatalf("downstream request ID %q does not match response ID %q",
			downstreamID, responseID)
	}

	if rec.Code != http.StatusNoContent {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusNoContent)
	}
}
