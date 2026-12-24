package waha

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"strings"
	"time"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

var allowedImageMIMEs = map[string]struct{}{
	"image/jpeg": {},
	"image/png":  {},
	"image/webp": {},
}

// Client implements ports.WhatsAppGateway against WAHA HTTP API.
// Every session-scoped method accepts sessionName (default "default").
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	sleepFn    func(ctx context.Context, d time.Duration) error
}

var _ ports.WhatsAppGateway = (*Client)(nil)

func NewClient(baseURL, apiKey string) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 20 * time.Second},
		sleepFn:    sleepContext,
	}
}

func resolveSession(sessionName string) string {
	if strings.TrimSpace(sessionName) == "" {
		return domain.DefaultWAHASession
	}
	return strings.TrimSpace(sessionName)
}

func (c *Client) CheckConnection(ctx context.Context, sessionName string) (bool, error) {
	session := resolveSession(sessionName)
	req, err := c.newRequest(ctx, http.MethodGet, fmt.Sprintf("/api/sessions/%s", session), nil)
	if err != nil {
		return false, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, nil
	}
	var out struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return false, err
	}
	return strings.EqualFold(out.Status, "WORKING"), nil
}

func (c *Client) GetQR(ctx context.Context, sessionName string) (string, string, error) {
	session := resolveSession(sessionName)
	req, err := c.newRequest(ctx, http.MethodGet, fmt.Sprintf("/api/%s/auth/qr?format=image", session), nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnprocessableEntity {
		if connected, _ := c.CheckConnection(ctx, session); connected {
			return "", domain.HealthConnected, nil
		}
		_ = c.startSession(ctx, session)
		return "", "scan_qr", nil
	}
	if resp.StatusCode >= 400 {
		data, _ := io.ReadAll(resp.Body)
		return "", "", fmt.Errorf("waha qr HTTP %d: %s", resp.StatusCode, string(data))
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, domain.MaxWebhookBodyBytes))
	if err != nil {
		return "", "", err
	}
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if strings.Contains(ct, "image/") {
		return base64.StdEncoding.EncodeToString(raw), "scan_qr", nil
	}
	var out struct {
		Value string `json:"value"`
		Data  string `json:"data"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", "", err
	}
	qr := out.Data
	if qr == "" {
		qr = out.Value
	}
	if idx := strings.Index(qr, "base64,"); idx >= 0 {
		qr = qr[idx+len("base64,"):]
	}
	return strings.TrimSpace(qr), "scan_qr", nil
}

func (c *Client) startSession(ctx context.Context, session string) error {
	req, err := c.newRequest(ctx, http.MethodPost, "/api/sessions/start", map[string]string{"name": session})
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

func (c *Client) ListChats(ctx context.Context, sessionName string) ([]domain.WAHAChatSummary, error) {
	session := resolveSession(sessionName)
	req, err := c.newRequest(ctx, http.MethodGet, fmt.Sprintf("/api/%s/chats", session), nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		data, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("waha chats HTTP %d: %s", resp.StatusCode, string(data))
	}
	var raw []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}
	out := make([]domain.WAHAChatSummary, 0, len(raw))
	for _, r := range raw {
		out = append(out, domain.WAHAChatSummary{
			WAHAChatID: r.ID,
			Name:       r.Name,
		})
	}
	return out, nil
}

func (c *Client) SendSeen(ctx context.Context, sessionName, chatID string) error {
	session := resolveSession(sessionName)
	body := map[string]any{
		"session": session,
		"chatId":  chatID,
	}
	req, err := c.newRequest(ctx, http.MethodPost, "/api/sendSeen", body)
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
		return fmt.Errorf("waha sendSeen HTTP %d: %s", resp.StatusCode, string(data))
	}
	return nil
}

// SendText sends sendSeen, waits a randomized human anti-ban delay, and sends the message.
func (c *Client) SendText(ctx context.Context, sessionName, chatID, text, replyToMessageID string) error {
	session := resolveSession(sessionName)
	_ = c.SendSeen(ctx, session, chatID)

	delayRange := int64(domain.WAHAMaxReplyDelay - domain.WAHAMinReplyDelay)
	delay := domain.WAHAMinReplyDelay
	if delayRange > 0 {
		delay += time.Duration(rand.Int64N(delayRange))
	}
	if err := c.sleepFn(ctx, delay); err != nil {
		return err
	}

	body := map[string]any{
		"session": session,
		"chatId":  chatID,
		"text":    text,
	}
	if strings.TrimSpace(replyToMessageID) != "" {
		body["reply_to"] = strings.TrimSpace(replyToMessageID)
	}
	req, err := c.newRequest(ctx, http.MethodPost, "/api/sendText", body)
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
		return fmt.Errorf("waha sendText HTTP %d: %s", resp.StatusCode, string(data))
	}
	return nil
}

func (c *Client) DownloadMedia(ctx context.Context, mediaURL string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, mediaURL, nil)
	if err != nil {
		return nil, "", err
	}
	if c.apiKey != "" {
		req.Header.Set("X-Api-Key", c.apiKey)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, "", fmt.Errorf("waha media HTTP %d", resp.StatusCode)
	}
	mimeType := strings.ToLower(strings.TrimSpace(strings.Split(resp.Header.Get("Content-Type"), ";")[0]))
	if _, ok := allowedImageMIMEs[mimeType]; !ok {
		return nil, mimeType, domain.ErrUnsupportedMedia
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, domain.MaxWebhookBodyBytes))
	if err != nil {
		return nil, "", err
	}
	return data, mimeType, nil
}

func (c *Client) newRequest(ctx context.Context, method, path string, body any) (*http.Request, error) {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.apiKey != "" {
		req.Header.Set("X-Api-Key", c.apiKey)
	}
	return req, nil
}

func sleepContext(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
