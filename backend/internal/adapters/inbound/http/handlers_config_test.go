package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	httpapi "whatsapp-concierge/backend/internal/adapters/inbound/http"
	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
	"whatsapp-concierge/backend/internal/core/services"
)

type memCategoryRepo struct {
	items map[string]*domain.Category
}

func (r *memCategoryRepo) Create(_ context.Context, c *domain.Category) error {
	r.items[c.ID] = c
	return nil
}

func (r *memCategoryRepo) GetByID(_ context.Context, id string) (*domain.Category, error) {
	c, ok := r.items[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return c, nil
}

func (r *memCategoryRepo) List(_ context.Context) ([]domain.Category, error) {
	out := make([]domain.Category, 0, len(r.items))
	for _, c := range r.items {
		out = append(out, *c)
	}
	return out, nil
}

func (r *memCategoryRepo) Update(_ context.Context, c *domain.Category) error {
	r.items[c.ID] = c
	return nil
}

func (r *memCategoryRepo) Delete(_ context.Context, id string) error {
	delete(r.items, id)
	return nil
}

type memChatRepo struct {
	byID   map[string]*domain.Chat
	byWAHA map[string]*domain.Chat
}

func newMemChatRepo() *memChatRepo {
	return &memChatRepo{
		byID:   make(map[string]*domain.Chat),
		byWAHA: make(map[string]*domain.Chat),
	}
}

func (r *memChatRepo) Create(_ context.Context, c *domain.Chat) error {
	if _, exists := r.byWAHA[c.WAHAChatID]; exists {
		return domain.ErrDuplicate
	}
	cp := *c
	r.byID[c.ID] = &cp
	r.byWAHA[c.WAHAChatID] = &cp
	return nil
}

func (r *memChatRepo) GetByID(_ context.Context, id string) (*domain.Chat, error) {
	c, ok := r.byID[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	cp := *c
	return &cp, nil
}

func (r *memChatRepo) GetByWAHAChatID(_ context.Context, wahaChatID string) (*domain.Chat, error) {
	c, ok := r.byWAHA[wahaChatID]
	if !ok {
		return nil, domain.ErrNotFound
	}
	cp := *c
	return &cp, nil
}

func (r *memChatRepo) List(_ context.Context) ([]domain.Chat, error) {
	out := make([]domain.Chat, 0, len(r.byID))
	for _, c := range r.byID {
		out = append(out, *c)
	}
	return out, nil
}

func (r *memChatRepo) Update(_ context.Context, c *domain.Chat) error {
	cp := *c
	r.byID[c.ID] = &cp
	r.byWAHA[c.WAHAChatID] = &cp
	return nil
}

func (r *memChatRepo) Delete(_ context.Context, id string) error {
	if c, ok := r.byID[id]; ok {
		delete(r.byWAHA, c.WAHAChatID)
		delete(r.byID, id)
	}
	return nil
}

func newTestConfigServer() (*httpapi.Server, *memCategoryRepo, *memChatRepo) {
	cats := &memCategoryRepo{
		items: map[string]*domain.Category{
			"cat-1": {ID: "cat-1", Name: "Chicos Salidas", AutonomyMode: domain.AutonomyApproval},
		},
	}
	chats := newMemChatRepo()
	srv := httpapi.NewServer(httpapi.ServerDeps{
		AppAPIToken:  "secret-token",
		Categories:   cats,
		Chats:        chats,
		DiscoverySvc: services.NewDiscoveryService(chats, nil, nil, nil, nil, func() string { return "id" }),
		GetLLM:       func() ports.LLMGateway { return nil },
	})
	return srv, cats, chats
}

func authedJSONReq(method, path string, body any) *http.Request {
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(method, path, bytes.NewReader(b))
	req.Header.Set("Authorization", "Bearer secret-token")
	req.Header.Set("Content-Type", "application/json")
	return req
}

func TestHandleCreateChatsBatch(t *testing.T) {
	t.Run("creates 3 chats in batch", func(t *testing.T) {
		srv, _, _ := newTestConfigServer()
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, authedJSONReq(http.MethodPost, "/api/v1/chats/batch", map[string]any{
			"category_id": "cat-1",
			"chats": []map[string]string{
				{"waha_chat_id": "1@g.us", "name": "Grupo 1"},
				{"waha_chat_id": "2@g.us", "name": "Grupo 2"},
				{"waha_chat_id": "3@c.us", "name": "Contacto 3"},
			},
		}))
		if rec.Code != http.StatusCreated {
			t.Fatalf("code = %d, want 201 (body: %s)", rec.Code, rec.Body.String())
		}
		var resp struct {
			Created           []domain.Chat `json:"created"`
			Skipped           []string      `json:"skipped"`
			DiscoveryEnqueued int           `json:"discovery_enqueued"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if len(resp.Created) != 3 || len(resp.Skipped) != 0 {
			t.Fatalf("got created=%d skipped=%d, want 3 and 0", len(resp.Created), len(resp.Skipped))
		}
	})

	t.Run("deduplicates payload and skips existing chats", func(t *testing.T) {
		srv, _, chats := newTestConfigServer()
		_ = chats.Create(context.Background(), &domain.Chat{
			ID:         "existing-1",
			WAHAChatID: "1@g.us",
			CategoryID: "cat-1",
			Name:       "Existente",
		})
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, authedJSONReq(http.MethodPost, "/api/v1/chats/batch", map[string]any{
			"category_id": "cat-1",
			"chats": []map[string]string{
				{"waha_chat_id": "1@g.us", "name": "Duplicado existente"},
				{"waha_chat_id": "2@g.us", "name": "Nuevo"},
				{"waha_chat_id": "2@g.us", "name": "Duplicado payload"},
			},
		}))
		if rec.Code != http.StatusCreated {
			t.Fatalf("code = %d, want 201", rec.Code)
		}
		var resp struct {
			Created []domain.Chat `json:"created"`
			Skipped []string      `json:"skipped"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &resp)
		if len(resp.Created) != 1 || resp.Created[0].WAHAChatID != "2@g.us" {
			t.Fatalf("unexpected created: %+v", resp.Created)
		}
		if len(resp.Skipped) != 1 || resp.Skipped[0] != "1@g.us" {
			t.Fatalf("unexpected skipped: %+v", resp.Skipped)
		}
	})

	t.Run("auto_discover false enqueues 0", func(t *testing.T) {
		srv, _, _ := newTestConfigServer()
		autoDiscover := false
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, authedJSONReq(http.MethodPost, "/api/v1/chats/batch", map[string]any{
			"category_id":   "cat-1",
			"history_days":  7,
			"auto_discover": autoDiscover,
			"chats": []map[string]string{
				{"waha_chat_id": "10@g.us", "name": "Grupo 10"},
			},
		}))
		if rec.Code != http.StatusCreated {
			t.Fatalf("code = %d, want 201", rec.Code)
		}
		var resp struct {
			DiscoveryEnqueued int `json:"discovery_enqueued"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &resp)
		if resp.DiscoveryEnqueued != 0 {
			t.Fatalf("discovery_enqueued = %d, want 0", resp.DiscoveryEnqueued)
		}
	})

	t.Run("validations", func(t *testing.T) {
		srv, _, _ := newTestConfigServer()

		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, authedJSONReq(http.MethodPost, "/api/v1/chats/batch", map[string]any{
			"category_id": "cat-1",
			"chats":       []map[string]string{},
		}))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("empty chats code = %d, want 400", rec.Code)
		}

		rec = httptest.NewRecorder()
		srv.ServeHTTP(rec, authedJSONReq(http.MethodPost, "/api/v1/chats/batch", map[string]any{
			"category_id":  "cat-1",
			"history_days": 31,
			"chats":        []map[string]string{{"waha_chat_id": "1@g.us", "name": "G1"}},
		}))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("bad history_days code = %d, want 400", rec.Code)
		}

		rec = httptest.NewRecorder()
		srv.ServeHTTP(rec, authedJSONReq(http.MethodPost, "/api/v1/chats/batch", map[string]any{
			"category_id": "missing-cat",
			"chats":       []map[string]string{{"waha_chat_id": "1@g.us", "name": "G1"}},
		}))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("missing category code = %d, want 404", rec.Code)
		}
	})
}

func TestHandleCreateChatAutoDiscoverFalse(t *testing.T) {
	srv, _, chats := newTestConfigServer()
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, authedJSONReq(http.MethodPost, "/api/v1/chats", map[string]any{
		"waha_chat_id":  "99@g.us",
		"category_id":   "cat-1",
		"name":          "Grupo 99",
		"history_days":  7,
		"auto_discover": false,
	}))
	if rec.Code != http.StatusCreated {
		t.Fatalf("code = %d, want 201 (body: %s)", rec.Code, rec.Body.String())
	}
	if _, err := chats.GetByWAHAChatID(context.Background(), "99@g.us"); err != nil {
		t.Fatalf("expected chat to be stored: %v", err)
	}
}
