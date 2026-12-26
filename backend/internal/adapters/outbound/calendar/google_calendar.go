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
	location *time.Location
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
		location: time.UTC,
	}
}

// SetTimezone configures the IANA timezone used when scheduling timed Calendar events.
func (g *GoogleCalendarAdapter) SetTimezone(tz string) error {
	trimmed := strings.TrimSpace(tz)
	if trimmed == "" {
		g.mu.Lock()
		g.location = time.UTC
		g.mu.Unlock()
		return nil
	}
	loc, err := time.LoadLocation(trimmed)
	if err != nil {
		return err
	}
	g.mu.Lock()
	g.location = loc
	g.mu.Unlock()
	return nil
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
	g.mu.Lock()
	loc := g.location
	g.mu.Unlock()
	if loc == nil {
		loc = time.UTC
	}

	startDT, endDT, err := buildEventDateTimes(in.Date, in.Time, loc)
	if err != nil {
		return "", err
	}
	ev.Start = startDT
	ev.End = endDT

	created, err := srv.Events.Insert(calID, ev).Context(ctx).Do()
	if err != nil {
		return "", fmt.Errorf("calendar insert: %w", err)
	}
	return created.Id, nil
}

func buildEventDateTimes(dateStr, timeStr string, loc *time.Location) (*gcal.EventDateTime, *gcal.EventDateTime, error) {
	if loc == nil {
		loc = time.UTC
	}
	if strings.TrimSpace(timeStr) == "" {
		return &gcal.EventDateTime{Date: dateStr}, &gcal.EventDateTime{Date: dateStr}, nil
	}
	start, err := time.ParseInLocation("2006-01-02 15:04", dateStr+" "+timeStr, loc)
	if err != nil {
		return nil, nil, fmt.Errorf("parse event datetime: %w", err)
	}
	end := start.Add(time.Hour)
	tz := loc.String()
	return &gcal.EventDateTime{DateTime: start.Format(time.RFC3339), TimeZone: tz},
		&gcal.EventDateTime{DateTime: end.Format(time.RFC3339), TimeZone: tz},
		nil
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
