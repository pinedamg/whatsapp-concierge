package waha

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"whatsapp-concierge/backend/internal/core/domain"
)

func (c *Client) ListChats(ctx context.Context, sessionName string) ([]domain.WAHAChatSummary, error) {
	session := resolveSession(sessionName)
	req, err := c.newRequest(ctx, http.MethodGet, fmt.Sprintf("/api/%s/chats/overview?limit=100", session), nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return c.listChatsBasic(ctx, session)
	}
	if resp.StatusCode >= 400 {
		data, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("waha chats HTTP %d: %s", resp.StatusCode, string(data))
	}

	var raw []struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Picture     string `json:"picture"`
		LastMessage *struct {
			Timestamp int64  `json:"timestamp"`
			Body      string `json:"body"`
		} `json:"lastMessage"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}

	out := make([]domain.WAHAChatSummary, 0, len(raw))
	for _, r := range raw {
		isGroup := strings.HasSuffix(r.ID, "@g.us")
		item := domain.WAHAChatSummary{
			WAHAChatID: r.ID,
			Name:       cleanChatDisplayName(r.Name, r.ID),
			IsGroup:    isGroup,
			AvatarURL:  strings.TrimSpace(r.Picture),
		}
		if r.LastMessage != nil {
			if r.LastMessage.Timestamp > 0 {
				ts := time.Unix(r.LastMessage.Timestamp, 0).UTC()
				item.LastMessageAt = &ts
			}
			preview := strings.Join(strings.Fields(r.LastMessage.Body), " ")
			if runes := []rune(preview); len(runes) > 80 {
				preview = string(runes[:80]) + "…"
			}
			item.LastMessagePreview = preview
		}
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool {
		ti, tj := out[i].LastMessageAt, out[j].LastMessageAt
		if ti == nil && tj == nil {
			return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
		}
		if ti == nil {
			return false
		}
		if tj == nil {
			return true
		}
		return ti.After(*tj)
	})
	return out, nil
}

func (c *Client) listChatsBasic(ctx context.Context, session string) ([]domain.WAHAChatSummary, error) {
	req, err := c.newRequest(ctx, http.MethodGet, fmt.Sprintf("/api/%s/chats?limit=100", session), nil)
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
			Name:       cleanChatDisplayName(r.Name, r.ID),
			IsGroup:    strings.HasSuffix(r.ID, "@g.us"),
		})
	}
	return out, nil
}

func cleanChatDisplayName(name, rawID string) string {
	n := strings.TrimSpace(name)
	if n != "" {
		if idx := strings.Index(n, "@"); idx > 0 && (strings.HasSuffix(n, "@c.us") || strings.HasSuffix(n, "@g.us") || strings.HasSuffix(n, "@lid")) {
			return n[:idx]
		}
		return n
	}
	if idx := strings.Index(rawID, "@"); idx > 0 {
		return rawID[:idx]
	}
	return rawID
}
