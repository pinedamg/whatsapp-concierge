package calendar

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	gcal "google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"

	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

// GoogleCalendarAdapter wraps OAuth2 tokens encrypted in app_settings and persists refreshed tokens.
// 100% optional at startup: when unconfigured, IsConfigured() returns false without crashing.
type GoogleCalendarAdapter struct {
	oauthCfg *oauth2.Config
	settings ports.SettingsRepository
	box      ports.SecretBox
	mu       sync.Mutex
}

var _ ports.CalendarGateway = (*GoogleCalendarAdapter)(nil)

func NewGoogleCalendarAdapter(clientID, clientSecret, redirectURL string, settings ports.SettingsRepository, box ports.SecretBox) *GoogleCalendarAdapter {
	var cfg *oauth2.Config
	if clientID != "" && clientSecret != "" && redirectURL != "" {
		cfg = &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL,
			Scopes:       []string{gcal.CalendarEventsScope},
			Endpoint:     google.Endpoint,
		}
	}
	return &GoogleCalendarAdapter{
		oauthCfg: cfg,
		settings: settings,
		box:      box,
	}
}

func (g *GoogleCalendarAdapter) IsConfigured() bool {
	return g.oauthCfg != nil
}

func (g *GoogleCalendarAdapter) AuthURL(state string) (string, error) {
	if !g.IsConfigured() {
		return "", domain.ErrCalendarDisabled
	}
	return g.oauthCfg.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.ApprovalForce), nil
}

func (g *GoogleCalendarAdapter) ExchangeCode(ctx context.Context, code string) error {
	if !g.IsConfigured() {
		return domain.ErrCalendarDisabled
	}
	tok, err := g.oauthCfg.Exchange(ctx, code)
	if err != nil {
		return fmt.Errorf("oauth exchange: %w", err)
	}
	return g.saveToken(ctx, tok)
}

func (g *GoogleCalendarAdapter) Status(ctx context.Context) string {
	if !g.IsConfigured() {
		return domain.HealthUnlinked
	}
	tok, err := g.loadToken(ctx)
	if err != nil || tok == nil {
		return domain.HealthUnlinked
	}
	if !tok.Valid() && tok.RefreshToken == "" {
		return domain.HealthExpired
	}
	return domain.HealthLinked
}

func (g *GoogleCalendarAdapter) CreateEvent(ctx context.Context, in ports.CalendarEventInput) (string, error) {
	if !g.IsConfigured() {
		return "", domain.ErrCalendarDisabled
	}
	tok, err := g.loadToken(ctx)
	if err != nil || tok == nil {
		return "", domain.ErrCalendarUnlinked
	}

	ts := &persistingTokenSource{
		base:    g.oauthCfg.TokenSource(ctx, tok),
		lastTok: tok,
		persist: func(newTok *oauth2.Token) {
			_ = g.saveToken(context.Background(), newTok)
		},
	}

	srv, err := gcal.NewService(ctx, option.WithTokenSource(ts))
	if err != nil {
		return "", fmt.Errorf("calendar service: %w", err)
	}

	calID := strings.TrimSpace(in.CalendarID)
	if calID == "" {
		calID = "primary"
	}

	ev := &gcal.Event{
		Summary:     in.Title,
		Description: in.Description,
		Location:    in.Location,
	}
	if strings.TrimSpace(in.Time) == "" {
		ev.Start = &gcal.EventDateTime{Date: in.Date}
		ev.End = &gcal.EventDateTime{Date: in.Date}
	} else {
		start, err := time.Parse("2006-01-02 15:04", in.Date+" "+in.Time)
		if err != nil {
			return "", fmt.Errorf("parse event datetime: %w", err)
		}
		end := start.Add(time.Hour)
		ev.Start = &gcal.EventDateTime{DateTime: start.Format(time.RFC3339)}
		ev.End = &gcal.EventDateTime{DateTime: end.Format(time.RFC3339)}
	}

	created, err := srv.Events.Insert(calID, ev).Context(ctx).Do()
	if err != nil {
		return "", fmt.Errorf("calendar insert: %w", err)
	}
	return created.Id, nil
}

func (g *GoogleCalendarAdapter) saveToken(ctx context.Context, tok *oauth2.Token) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	raw, err := json.Marshal(tok)
	if err != nil {
		return err
	}
	enc, err := g.box.Encrypt(string(raw))
	if err != nil {
		return err
	}
	return g.settings.SetEncrypted(ctx, domain.SettingGoogleToken, enc)
}

func (g *GoogleCalendarAdapter) loadToken(ctx context.Context) (*oauth2.Token, error) {
	enc, err := g.settings.GetEncrypted(ctx, domain.SettingGoogleToken)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	dec, err := g.box.Decrypt(enc)
	if err != nil {
		return nil, err
	}
	var tok oauth2.Token
	if err := json.Unmarshal([]byte(dec), &tok); err != nil {
		return nil, err
	}
	return &tok, nil
}

type persistingTokenSource struct {
	mu      sync.Mutex
	base    oauth2.TokenSource
	lastTok *oauth2.Token
	persist func(*oauth2.Token)
}

func (p *persistingTokenSource) Token() (*oauth2.Token, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	tok, err := p.base.Token()
	if err != nil {
		return nil, err
	}
	if p.lastTok == nil || tok.AccessToken != p.lastTok.AccessToken || tok.RefreshToken != p.lastTok.RefreshToken {
		p.lastTok = tok
		if p.persist != nil {
			p.persist(tok)
		}
	}
	return tok, nil
}
