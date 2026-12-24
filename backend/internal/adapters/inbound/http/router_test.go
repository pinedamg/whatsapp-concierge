package httpapi_test

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"

	httpapi "whatsapp-concierge/backend/internal/adapters/inbound/http"
	"whatsapp-concierge/backend/internal/core/services"
)

func signHMAC512(secret string, body []byte) string {
	mac := hmac.New(sha512.New, []byte(secret))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

func TestRouterAuthAndHealthAndHMAC(t *testing.T) {
	srv := httpapi.NewServer(httpapi.ServerDeps{
		AppAPIToken:        "secret-token",
		WAHAWebhookHMACKey: "hmac-secret",
		Health:             services.NewHealthService(nil, nil, nil, nil, "default"),
	})

	// Public /healthz succeeds without auth.
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("/healthz code = %d, want 200", rec.Code)
	}
	if rec.Header().Get("X-Trace-Id") == "" {
		t.Error("expected X-Trace-Id header")
	}

	// Protected /api/v1/health returns 401 without token.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("/api/v1/health unauth code = %d, want 401", rec.Code)
	}

	// Protected /api/v1/health returns 200 with valid Bearer token.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	req.Header.Set("Authorization", "Bearer secret-token")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("/api/v1/health auth code = %d, want 200", rec.Code)
	}

	// Webhook rejects invalid HMAC.
	body := []byte(`{"event":"message"}`)
	req = httptest.NewRequest(http.MethodPost, "/webhooks/waha", bytes.NewReader(body))
	req.Header.Set("X-Webhook-Hmac", "deadbeef")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("/webhooks/waha bad hmac code = %d, want 401", rec.Code)
	}

	// Webhook accepts valid HMAC-SHA512 on raw body.
	req = httptest.NewRequest(http.MethodPost, "/webhooks/waha", bytes.NewReader(body))
	req.Header.Set("X-Webhook-Hmac", signHMAC512("hmac-secret", body))
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("/webhooks/waha valid hmac code = %d, want 202", rec.Code)
	}
}
