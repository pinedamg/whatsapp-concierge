package domain

import "errors"

var (
	ErrNotFound            = errors.New("resource not found")
	ErrDuplicate           = errors.New("duplicate resource")
	ErrConflict            = errors.New("resource conflict")
	ErrValidation          = errors.New("validation error")
	ErrUnauthorized        = errors.New("unauthorized")
	ErrInvalidHMAC         = errors.New("invalid webhook hmac")
	ErrLLMNotConfigured    = errors.New("llm provider not configured")
	ErrLLMRefusal          = errors.New("llm refused request")
	ErrLLMTruncated        = errors.New("llm output truncated")
	ErrModelNotLoaded      = errors.New("ml model not loaded")
	ErrCalendarUnlinked    = errors.New("google calendar not linked")
	ErrCalendarDisabled    = errors.New("google calendar not configured")
	ErrFCMDisabled         = errors.New("fcm not configured")
	ErrInvalidToken        = errors.New("invalid or expired fcm token")
	ErrUndoWindowExpired   = errors.New("undo window expired")
	ErrUnsupportedMedia    = errors.New("unsupported media mime type")
	ErrInvalidState        = errors.New("invalid oauth state")
	ErrRateLimited         = errors.New("outbound rate limit exceeded")
)
