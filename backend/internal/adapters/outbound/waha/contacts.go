package waha

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

const metadataCacheTTL = 5 * time.Minute

type cachedContacts struct {
	fetchedAt time.Time
	byDigits  map[string]string
}

type cachedGroupMeta struct {
	fetchedAt   time.Time
	senderNames map[string]string
	avatarURL   string
}

type cachedThumbs struct {
	fetchedAt time.Time
	byMsgID   map[string]string
}

var (
	metaMu        sync.Mutex
	contactsCache = make(map[string]cachedContacts)
	groupCache    = make(map[string]cachedGroupMeta)
	thumbsCache   = make(map[string]cachedThumbs)
)

// ResolveGroupSenders resolves LID/JID participant IDs to real contact names or pushnames
// and fetches the chat profile picture URL (cached 5 minutes).
func (c *Client) ResolveGroupSenders(ctx context.Context, sessionName, chatID string) (map[string]string, string) {
	session := resolveSession(sessionName)
	cacheKey := session + "|" + chatID

	metaMu.Lock()
	if cached, ok := groupCache[cacheKey]; ok && time.Since(cached.fetchedAt) < metadataCacheTTL {
		names := copyStringMap(cached.senderNames)
		avatar := cached.avatarURL
		metaMu.Unlock()
		return names, avatar
	}
	metaMu.Unlock()

	callCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	contacts := c.getContactsMap(callCtx, session)
	names := make(map[string]string)

	if strings.HasSuffix(chatID, "@g.us") {
		if req, err := c.newRequest(callCtx, http.MethodGet, fmt.Sprintf("/api/%s/groups/%s", session, chatID), nil); err == nil {
			if resp, err := c.httpClient.Do(req); err == nil {
				defer resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					var grp struct {
						Participants []struct {
							JID         string `json:"JID"`
							LID         string `json:"LID"`
							PhoneNumber string `json:"PhoneNumber"`
							DisplayName string `json:"DisplayName"`
						} `json:"Participants"`
					}
					if err := json.NewDecoder(resp.Body).Decode(&grp); err == nil {
						for _, p := range grp.Participants {
							digits := phoneDigits(p.PhoneNumber)
							if digits == "" {
								digits = phoneDigits(p.JID)
							}
							resolved := strings.TrimSpace(p.DisplayName)
							if resolved == "" && digits != "" {
								resolved = contacts[digits]
							}
							if resolved == "" && digits != "" {
								resolved = formatPhoneShort(digits)
							}
							if resolved == "" {
								continue
							}
							if p.LID != "" {
								names[p.LID] = resolved
							}
							if p.JID != "" {
								names[p.JID] = resolved
							}
							if p.PhoneNumber != "" {
								names[p.PhoneNumber] = resolved
							}
							if digits != "" {
								names[digits+"@c.us"] = resolved
								names[digits] = resolved
							}
						}
					}
				}
			}
		}
	} else {
		digits := phoneDigits(chatID)
		if name := contacts[digits]; name != "" {
			names[chatID] = name
		}
	}

	avatarURL := c.fetchProfilePicture(callCtx, session, chatID)

	metaMu.Lock()
	groupCache[cacheKey] = cachedGroupMeta{
		fetchedAt:   time.Now().UTC(),
		senderNames: copyStringMap(names),
		avatarURL:   avatarURL,
	}
	metaMu.Unlock()

	return names, avatarURL
}

func (c *Client) getContactsMap(ctx context.Context, session string) map[string]string {
	metaMu.Lock()
	if cached, ok := contactsCache[session]; ok && time.Since(cached.fetchedAt) < metadataCacheTTL {
		out := copyStringMap(cached.byDigits)
		metaMu.Unlock()
		return out
	}
	metaMu.Unlock()

	out := make(map[string]string)
	req, err := c.newRequest(ctx, http.MethodGet, fmt.Sprintf("/api/contacts/all?session=%s", session), nil)
	if err != nil {
		return out
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return out
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return out
	}
	var raw []struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Pushname string `json:"pushname"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return out
	}
	for _, ct := range raw {
		digits := phoneDigits(ct.ID)
		if digits == "" {
			continue
		}
		name := strings.TrimSpace(ct.Name)
		if name == "" {
			name = strings.TrimSpace(ct.Pushname)
		}
		if name != "" {
			out[digits] = name
		}
	}

	metaMu.Lock()
	contactsCache[session] = cachedContacts{
		fetchedAt: time.Now().UTC(),
		byDigits:  copyStringMap(out),
	}
	metaMu.Unlock()
	return out
}

func (c *Client) fetchProfilePicture(ctx context.Context, session, chatID string) string {
	req, err := c.newRequest(ctx, http.MethodGet, fmt.Sprintf("/api/contacts/profile-picture?contactId=%s&session=%s", chatID, session), nil)
	if err != nil {
		return ""
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	var out struct {
		ProfilePictureURL string `json:"profilePictureURL"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return ""
	}
	return strings.TrimSpace(out.ProfilePictureURL)
}

// GetMessageThumbnails returns lightweight inline JPEG thumbnails (base64, ~3KB)
// without downloading full media binaries.
func (c *Client) GetMessageThumbnails(ctx context.Context, sessionName, chatID string, limit int) map[string]string {
	session := resolveSession(sessionName)
	cacheKey := session + "|" + chatID
	if limit <= 0 {
		limit = 100
	}

	metaMu.Lock()
	if cached, ok := thumbsCache[cacheKey]; ok && time.Since(cached.fetchedAt) < metadataCacheTTL {
		out := copyStringMap(cached.byMsgID)
		metaMu.Unlock()
		return out
	}
	metaMu.Unlock()

	callCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	out := make(map[string]string)
	req, err := c.newRequest(callCtx, http.MethodGet, fmt.Sprintf("/api/%s/chats/%s/messages?limit=%d&downloadMedia=false", session, chatID, limit), nil)
	if err != nil {
		return out
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return out
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return out
	}
	var raw []struct {
		ID   string `json:"id"`
		Data *struct {
			Message *struct {
				ImageMessage *struct {
					JPEGThumbnail string `json:"JPEGThumbnail"`
				} `json:"imageMessage"`
			} `json:"Message"`
		} `json:"_data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return out
	}
	for _, m := range raw {
		if m.ID == "" || m.Data == nil || m.Data.Message == nil || m.Data.Message.ImageMessage == nil {
			continue
		}
		if thumb := strings.TrimSpace(m.Data.Message.ImageMessage.JPEGThumbnail); thumb != "" {
			out[m.ID] = thumb
		}
	}

	metaMu.Lock()
	thumbsCache[cacheKey] = cachedThumbs{
		fetchedAt: time.Now().UTC(),
		byMsgID:   copyStringMap(out),
	}
	metaMu.Unlock()
	return out
}

func phoneDigits(jid string) string {
	if jid == "" || strings.HasSuffix(jid, "@lid") || strings.HasSuffix(jid, "@g.us") {
		return ""
	}
	base := jid
	if idx := strings.Index(base, "@"); idx >= 0 {
		base = base[:idx]
	}
	if idx := strings.Index(base, ":"); idx >= 0 {
		base = base[:idx]
	}
	var b strings.Builder
	for _, r := range base {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func formatPhoneShort(digits string) string {
	if len(digits) > 4 {
		return "+" + digits
	}
	return digits
}

func copyStringMap(src map[string]string) map[string]string {
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}
