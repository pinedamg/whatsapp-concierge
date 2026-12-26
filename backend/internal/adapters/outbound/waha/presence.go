package waha

import (
	"context"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"time"

	"whatsapp-concierge/backend/internal/core/domain"
)

// StartTyping sends POST /api/startTyping to emulate human typing indicator.
func (c *Client) StartTyping(ctx context.Context, sessionName, chatID string) error {
	session := resolveSession(sessionName)
	body := map[string]any{
		"session": session,
		"chatId":  chatID,
	}
	req, err := c.newRequest(ctx, http.MethodPost, "/api/startTyping", body)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		data, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("waha startTyping HTTP %d: %s", resp.StatusCode, string(data))
	}
	return nil
}

// StopTyping sends POST /api/stopTyping to clear the typing indicator.
func (c *Client) StopTyping(ctx context.Context, sessionName, chatID string) error {
	session := resolveSession(sessionName)
	body := map[string]any{
		"session": session,
		"chatId":  chatID,
	}
	req, err := c.newRequest(ctx, http.MethodPost, "/api/stopTyping", body)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		data, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("waha stopTyping HTTP %d: %s", resp.StatusCode, string(data))
	}
	return nil
}

func (c *Client) checkRateLimit(chatID string) error {
	c.rateMu.Lock()
	defer c.rateMu.Unlock()
	now := c.nowFn()
	cutoff := now.Add(-1 * time.Hour)
	recent := c.sentByChat[chatID][:0]
	for _, ts := range c.sentByChat[chatID] {
		if ts.After(cutoff) {
			recent = append(recent, ts)
		}
	}
	c.sentByChat[chatID] = recent
	if len(recent) >= domain.WAHAMaxMsgsPerChatPerHour {
		return domain.ErrRateLimited
	}
	if len(recent) > 0 && now.Sub(recent[len(recent)-1]) < domain.WAHAMinSendInterval {
		return domain.ErrRateLimited
	}
	return nil
}

func (c *Client) recordSend(chatID string) {
	c.rateMu.Lock()
	defer c.rateMu.Unlock()
	c.sentByChat[chatID] = append(c.sentByChat[chatID], c.nowFn())
}

func randomDurationBetween(minD, maxD time.Duration) time.Duration {
	if maxD <= minD {
		return minD
	}
	return minD + time.Duration(rand.Int64N(int64(maxD-minD)))
}

func typingDurationForText(text string) time.Duration {
	baseMs := int64(len([]rune(text))) * domain.WAHATypingMsPerChar
	// ±25% jitter
	jitterRange := baseMs / 2
	var jitteredMs int64
	if jitterRange > 0 {
		jitteredMs = baseMs - baseMs/4 + rand.Int64N(jitterRange+1)
	} else {
		jitteredMs = baseMs
	}
	d := time.Duration(jitteredMs) * time.Millisecond
	if d < domain.WAHATypingMinDelay {
		return domain.WAHATypingMinDelay
	}
	if d > domain.WAHATypingMaxDelay {
		return domain.WAHATypingMaxDelay
	}
	return d
}
