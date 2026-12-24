package config_test

import (
	"log/slog"
	"testing"

	"whatsapp-concierge/backend/internal/platform/config"
)

const validKey = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func TestConfigLoadFailFast(t *testing.T) {
	t.Setenv("APP_API_TOKEN", "")
	t.Setenv("APP_ENCRYPTION_KEY", validKey)
	t.Setenv("WAHA_WEBHOOK_HMAC_KEY", "hmac")
	if _, err := config.Load(); err == nil {
		t.Fatal("expected error when APP_API_TOKEN is missing")
	}

	t.Setenv("APP_API_TOKEN", "tok")
	t.Setenv("APP_ENCRYPTION_KEY", "bad")
	if _, err := config.Load(); err == nil {
		t.Fatal("expected error when APP_ENCRYPTION_KEY is invalid")
	}

	t.Setenv("APP_ENCRYPTION_KEY", validKey)
	t.Setenv("WAHA_WEBHOOK_HMAC_KEY", "")
	if _, err := config.Load(); err == nil {
		t.Fatal("expected error when WAHA_WEBHOOK_HMAC_KEY is missing")
	}
}

func TestConfigLoadOptionalFCMAndCalendar(t *testing.T) {
	t.Setenv("APP_API_TOKEN", "tok")
	t.Setenv("APP_ENCRYPTION_KEY", validKey)
	t.Setenv("WAHA_WEBHOOK_HMAC_KEY", "hmac")
	t.Setenv("GOOGLE_CLIENT_ID", "")
	t.Setenv("GOOGLE_CLIENT_SECRET", "")
	t.Setenv("GOOGLE_REDIRECT_URL", "")
	t.Setenv("FCM_CREDENTIALS_FILE", "")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("expected valid config without FCM/Calendar, got: %v", err)
	}
	if cfg.HasGoogleCalendar() {
		t.Fatal("expected HasGoogleCalendar false")
	}
	if cfg.HasFCM() {
		t.Fatal("expected HasFCM false")
	}
	if cfg.WAHASession != "default" {
		t.Fatalf("got session %q, want default", cfg.WAHASession)
	}
}

func TestConfigCanonicalEnvAliasesAndLogLevel(t *testing.T) {
	t.Setenv("APP_API_TOKEN", "tok")
	t.Setenv("APP_ENCRYPTION_KEY", validKey)
	t.Setenv("WAHA_WEBHOOK_HMAC_KEY", "hmac")
	t.Setenv("SQLITE_PATH", "/tmp/canonical.db")
	t.Setenv("APP_PORT", "9090")
	t.Setenv("WAHA_SESSION_NAME", "family")
	t.Setenv("GOOGLE_OAUTH_CLIENT_ID", "cid")
	t.Setenv("GOOGLE_OAUTH_CLIENT_SECRET", "csec")
	t.Setenv("GOOGLE_OAUTH_REDIRECT_URL", "https://example.com/cb")
	t.Setenv("FCM_SERVICE_ACCOUNT_JSON", "/app/secrets/fcm.json")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.DBPath != "/tmp/canonical.db" {
		t.Fatalf("DBPath = %q, want /tmp/canonical.db", cfg.DBPath)
	}
	if cfg.Port != 9090 || cfg.ListenAddr != ":9090" {
		t.Fatalf("Port=%d ListenAddr=%q, want 9090/:9090", cfg.Port, cfg.ListenAddr)
	}
	if cfg.WAHASession != "family" {
		t.Fatalf("WAHASession = %q, want family", cfg.WAHASession)
	}
	if !cfg.HasGoogleCalendar() || !cfg.HasFCM() {
		t.Fatal("expected Google Calendar and FCM enabled from canonical env vars")
	}
	if config.ParseLogLevel("debug") != slog.LevelDebug {
		t.Fatal("expected debug level")
	}
	if config.ParseLogLevel("warn") != slog.LevelWarn {
		t.Fatal("expected warn level")
	}
	if config.ParseLogLevel("error") != slog.LevelError {
		t.Fatal("expected error level")
	}
	if config.ParseLogLevel("unknown") != slog.LevelInfo {
		t.Fatal("expected info fallback level")
	}
}
