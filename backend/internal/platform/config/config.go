package config

import (
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"

	"whatsapp-concierge/backend/internal/core/domain"
)

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	ListenAddr string
	DBPath     string
	MLModelDir string
	PublicURL  string

	// Required security secrets
	AppAPIToken        string
	AppEncryptionKey   string
	WAHAWebhookHMACKey string

	// WAHA integration
	WAHABaseURL string
	WAHAAPIKey  string
	WAHASession string

	// Optional Google Calendar OAuth
	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string

	// Optional Firebase Cloud Messaging
	FCMCredentialsFile string
	FCMProjectID       string

	// Optional initial LLM defaults (can also be set in DB via UI/API)
	LLMProvider string
	LLMModel    string
	LLMAPIKey   string
	LLMBaseURL  string

	// Operational flags
	OCRBinary string
	LogLevel  string
	Timezone  string
	Port      int
}

// Load reads configuration from environment variables and fails fast if required secrets are missing or invalid.
func Load() (*Config, error) {
	cfg := &Config{
		ListenAddr:         envOrDefault("LISTEN_ADDR", ":8080"),
		DBPath:             envFirstOrDefault([]string{"SQLITE_PATH", "DB_PATH"}, "/data/db/concierge.db"),
		MLModelDir:         envOrDefault("ML_MODEL_DIR", "/data/models"),
		PublicURL:          strings.TrimRight(os.Getenv("PUBLIC_URL"), "/"),
		AppAPIToken:        strings.TrimSpace(os.Getenv("APP_API_TOKEN")),
		AppEncryptionKey:   strings.TrimSpace(os.Getenv("APP_ENCRYPTION_KEY")),
		WAHAWebhookHMACKey: strings.TrimSpace(os.Getenv("WAHA_WEBHOOK_HMAC_KEY")),
		WAHABaseURL:        strings.TrimRight(envOrDefault("WAHA_BASE_URL", "http://waha:3000"), "/"),
		WAHAAPIKey:         strings.TrimSpace(os.Getenv("WAHA_API_KEY")),
		WAHASession:        envFirstOrDefault([]string{"WAHA_SESSION_NAME", "WAHA_SESSION"}, domain.DefaultWAHASession),
		GoogleClientID:     envFirstOrDefault([]string{"GOOGLE_OAUTH_CLIENT_ID", "GOOGLE_CLIENT_ID"}, ""),
		GoogleClientSecret: envFirstOrDefault([]string{"GOOGLE_OAUTH_CLIENT_SECRET", "GOOGLE_CLIENT_SECRET"}, ""),
		GoogleRedirectURL:  envFirstOrDefault([]string{"GOOGLE_OAUTH_REDIRECT_URL", "GOOGLE_REDIRECT_URL"}, ""),
		FCMCredentialsFile: envFirstOrDefault([]string{"FCM_SERVICE_ACCOUNT_JSON", "FCM_CREDENTIALS_FILE"}, ""),
		FCMProjectID:       strings.TrimSpace(os.Getenv("FCM_PROJECT_ID")),
		LLMProvider:        strings.TrimSpace(os.Getenv("LLM_PROVIDER")),
		LLMModel:           strings.TrimSpace(os.Getenv("LLM_MODEL")),
		LLMAPIKey:          strings.TrimSpace(os.Getenv("LLM_API_KEY")),
		LLMBaseURL:         strings.TrimSpace(os.Getenv("LLM_BASE_URL")),
		OCRBinary:          envOrDefault("OCR_BINARY", "tesseract"),
		LogLevel:           envOrDefault("LOG_LEVEL", "info"),
		Timezone:           envFirstOrDefault([]string{"APP_TIMEZONE", "TZ"}, "UTC"),
	}
	if p := envFirstOrDefault([]string{"APP_PORT", "PORT"}, ""); p != "" {
		port, err := strconv.Atoi(p)
		if err != nil || port <= 0 || port > 65535 {
			return nil, fmt.Errorf("invalid PORT: %q", p)
		}
		cfg.Port = port
		if os.Getenv("LISTEN_ADDR") == "" {
			cfg.ListenAddr = fmt.Sprintf(":%d", port)
		}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// Validate checks required security variables. FCM and Google Calendar are intentionally optional.
func (c *Config) Validate() error {
	if c.AppAPIToken == "" {
		return errors.New("APP_API_TOKEN is required")
	}
	if len(c.AppEncryptionKey) != domain.EncryptionKeyHexLen {
		return errors.New("APP_ENCRYPTION_KEY must be exactly 64 hex characters (32 bytes)")
	}
	if _, err := hex.DecodeString(c.AppEncryptionKey); err != nil {
		return errors.New("APP_ENCRYPTION_KEY must be valid hexadecimal")
	}
	if c.WAHAWebhookHMACKey == "" {
		return errors.New("WAHA_WEBHOOK_HMAC_KEY is required")
	}
	return nil
}

// HasGoogleCalendar reports whether optional Google Calendar OAuth credentials are present.
func (c *Config) HasGoogleCalendar() bool {
	return c.GoogleClientID != "" && c.GoogleClientSecret != "" && c.GoogleRedirectURL != ""
}

// HasFCM reports whether optional FCM credentials are configured.
func (c *Config) HasFCM() bool {
	return c.FCMCredentialsFile != ""
}

// ParseLogLevel converts a string log level into slog.Level.
func ParseLogLevel(s string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envFirstOrDefault(keys []string, fallback string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return fallback
}
