package httpapi

import (
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/hex"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"whatsapp-concierge/backend/internal/platform/trace"
)

type authCtxKey struct{}

// Identity represents the authenticated caller stored in request context.
// Today populated from APP_API_TOKEN; replaceable with JWT/OAuth without touching handlers.
type Identity struct {
	Subject string
}

// IdentityFromContext returns the authenticated Identity if present.
func IdentityFromContext(ctx context.Context) (Identity, bool) {
	id, ok := ctx.Value(authCtxKey{}).(Identity)
	return id, ok
}

// WithTraceAndLog attaches X-Trace-Id and emits structured JSON logs.
func WithTraceAndLog(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, id := trace.Ensure(r.Context())
		if incoming := strings.TrimSpace(r.Header.Get("X-Trace-Id")); incoming != "" {
			id = incoming
			ctx = trace.WithTraceID(ctx, id)
		}
		w.Header().Set("X-Trace-Id", id)
		start := time.Now()
		next.ServeHTTP(w, r.WithContext(ctx))
		if log != nil {
			log.InfoContext(ctx, "http_request",
				"method", r.Method,
				"path", r.URL.Path,
				"trace_id", id,
				"duration_ms", time.Since(start).Milliseconds(),
			)
		}
	})
}

// RequireBearerAuth validates Authorization: Bearer <token> using constant-time comparison
// and stores Identity in context.Context.
func RequireBearerAuth(expectedToken string, next http.Handler) http.Handler {
	expected := []byte(expectedToken)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		const prefix = "Bearer "
		if !strings.HasPrefix(authHeader, prefix) {
			writeError(w, r, http.StatusUnauthorized, "unauthorized", "missing or invalid authorization header")
			return
		}
		got := []byte(strings.TrimPrefix(authHeader, prefix))
		if len(got) != len(expected) || subtle.ConstantTimeCompare(got, expected) != 1 {
			writeError(w, r, http.StatusUnauthorized, "unauthorized", "invalid api token")
			return
		}
		ctx := context.WithValue(r.Context(), authCtxKey{}, Identity{Subject: "owner"})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// VerifyWAHAHMAC validates X-Webhook-Hmac using HMAC-SHA512 over rawBody.
func VerifyWAHAHMAC(secret string, rawBody []byte, headerSig string) bool {
	if secret == "" || headerSig == "" {
		return false
	}
	sig := strings.TrimSpace(headerSig)
	sig = strings.TrimPrefix(sig, "sha512=")
	mac := hmac.New(sha512.New, []byte(secret))
	mac.Write(rawBody)
	expectedHex := hex.EncodeToString(mac.Sum(nil))
	return subtle.ConstantTimeCompare([]byte(strings.ToLower(sig)), []byte(strings.ToLower(expectedHex))) == 1
}
