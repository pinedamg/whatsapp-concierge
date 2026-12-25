package llm

import (
	"context"
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultRetryBaseDelay = 4 * time.Second
	defaultRetryMaxDelay  = 60 * time.Second
	defaultMaxRetries     = 5
	pacingSafetyMargin    = 500 * time.Millisecond
)

// ModelRateLimitProfile describes documented Free Tier quotas for a Gemini model.
type ModelRateLimitProfile struct {
	RPM         int
	TPM         int
	RPD         int
	MinInterval time.Duration
	Notes       string
}

var geminiRateLimitProfiles = map[string]ModelRateLimitProfile{
	"gemini-3.5-flash-lite": {
		RPM:         15,
		TPM:         250000,
		RPD:         500,
		MinInterval: 4500 * time.Millisecond,
		Notes:       "Free tier auditado (recomendado)",
	},
	"gemini-3.1-flash-lite": {
		RPM:         15,
		TPM:         250000,
		RPD:         500,
		MinInterval: 4500 * time.Millisecond,
		Notes:       "Free tier auditado (fallback 1)",
	},
	"gemini-2.5-flash-lite": {
		RPM:         10,
		TPM:         250000,
		RPD:         20,
		MinInterval: 6500 * time.Millisecond,
		Notes:       "Free tier auditado (20 RPD)",
	},
	"gemini-2.5-flash": {
		RPM:         5,
		TPM:         250000,
		RPD:         20,
		MinInterval: 13000 * time.Millisecond,
		Notes:       "Free tier auditado (5 RPM / 20 RPD)",
	},
}

// LookupGeminiRateLimit returns the documented Free Tier profile for model,
// falling back to prefix matching and a conservative default when unknown.
func LookupGeminiRateLimit(model string) ModelRateLimitProfile {
	clean := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(model)), "models/")
	if p, ok := geminiRateLimitProfiles[clean]; ok {
		return p
	}
	for prefix, p := range geminiRateLimitProfiles {
		if strings.HasPrefix(clean, prefix) {
			return p
		}
	}
	if strings.Contains(clean, "flash-lite") {
		return ModelRateLimitProfile{
			RPM:         15,
			TPM:         250000,
			RPD:         500,
			MinInterval: 4500 * time.Millisecond,
			Notes:       "Estimado flash-lite (ver AI Studio)",
		}
	}
	if strings.Contains(clean, "flash") {
		return ModelRateLimitProfile{
			RPM:         10,
			TPM:         250000,
			RPD:         20,
			MinInterval: 6500 * time.Millisecond,
			Notes:       "Estimado flash (ver AI Studio)",
		}
	}
	return ModelRateLimitProfile{
		RPM:         5,
		TPM:         250000,
		RPD:         20,
		MinInterval: 13000 * time.Millisecond,
		Notes:       "Límite conservador (ver AI Studio)",
	}
}

// MinIntervalForRPM computes 60s/rpm + 500ms safety margin.
func MinIntervalForRPM(rpm int) time.Duration {
	if rpm <= 0 {
		return defaultRetryBaseDelay
	}
	return (time.Minute / time.Duration(rpm)) + pacingSafetyMargin
}

// PacingLimiter enforces proactive spacing between LLM HTTP requests (leaky bucket).
type PacingLimiter struct {
	mu          sync.Mutex
	minInterval time.Duration
	nextAllowed time.Time
}

func NewPacingLimiter(minInterval time.Duration) *PacingLimiter {
	return &PacingLimiter{minInterval: minInterval}
}

// Wait blocks until the next request slot is available or ctx is cancelled.
func (l *PacingLimiter) Wait(ctx context.Context) error {
	if l == nil || l.minInterval <= 0 {
		return nil
	}
	l.mu.Lock()
	now := time.Now()
	wait := time.Duration(0)
	if now.Before(l.nextAllowed) {
		wait = l.nextAllowed.Sub(now)
		l.nextAllowed = l.nextAllowed.Add(l.minInterval)
	} else {
		l.nextAllowed = now.Add(l.minInterval)
	}
	l.mu.Unlock()

	if wait <= 0 {
		return nil
	}
	return sleepWithContext(ctx, wait)
}

// Penalize pushes the global next-allowed window forward after a 429/503 response.
func (l *PacingLimiter) Penalize(delay time.Duration) {
	if l == nil || delay <= 0 {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	target := time.Now().Add(delay)
	if target.After(l.nextAllowed) {
		l.nextAllowed = target
	}
}

// HTTPStatusError carries HTTP status and optional Retry-After header for backoff decisions.
type HTTPStatusError struct {
	Provider   string
	StatusCode int
	Body       string
	RetryAfter time.Duration
}

func (e *HTTPStatusError) Error() string {
	return fmt.Sprintf("%s HTTP %d: %s", e.Provider, e.StatusCode, e.Body)
}

// ParseRetryAfter parses numeric seconds from a Retry-After header value.
func ParseRetryAfter(header string) time.Duration {
	header = strings.TrimSpace(header)
	if header == "" {
		return 0
	}
	if secs, err := strconv.Atoi(header); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second
	}
	return 0
}

// RetryConfig customizes backoff timing (used by tests to avoid long sleeps).
type RetryConfig struct {
	MaxRetries int
	BaseDelay  time.Duration
	MaxDelay   time.Duration
	Jitter     time.Duration
}

func defaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries: defaultMaxRetries,
		BaseDelay:  defaultRetryBaseDelay,
		MaxDelay:   defaultRetryMaxDelay,
		Jitter:     500 * time.Millisecond,
	}
}

// DoWithRetry executes fn with proactive pacing and exponential backoff on HTTP 429/503.
func DoWithRetry[T any](ctx context.Context, limiter *PacingLimiter, cfg RetryConfig, fn func(context.Context) (T, error)) (T, error) {
	var zero T
	if cfg.MaxRetries <= 0 {
		cfg.MaxRetries = defaultMaxRetries
	}
	if cfg.BaseDelay <= 0 {
		cfg.BaseDelay = defaultRetryBaseDelay
	}
	if cfg.MaxDelay <= 0 {
		cfg.MaxDelay = defaultRetryMaxDelay
	}

	var lastErr error
	for attempt := 0; attempt < cfg.MaxRetries; attempt++ {
		if err := limiter.Wait(ctx); err != nil {
			return zero, err
		}
		res, err := fn(ctx)
		if err == nil {
			return res, nil
		}
		lastErr = err

		httpErr, ok := err.(*HTTPStatusError)
		if !ok || (httpErr.StatusCode != 429 && httpErr.StatusCode != 503) {
			return zero, err
		}
		if attempt == cfg.MaxRetries-1 {
			break
		}

		delay := httpErr.RetryAfter
		if delay <= 0 {
			delay = cfg.BaseDelay << attempt
			if delay > cfg.MaxDelay {
				delay = cfg.MaxDelay
			}
		}
		if cfg.Jitter > 0 {
			delay += time.Duration(rand.Int64N(int64(cfg.Jitter)))
		}
		limiter.Penalize(delay)
		if sleepErr := sleepWithContext(ctx, delay); sleepErr != nil {
			return zero, sleepErr
		}
	}
	return zero, lastErr
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
