package config_test

import (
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
