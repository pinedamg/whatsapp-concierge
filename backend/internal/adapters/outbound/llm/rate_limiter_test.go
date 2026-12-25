package llm_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"whatsapp-concierge/backend/internal/adapters/outbound/llm"
	"whatsapp-concierge/backend/internal/core/domain"
)

func TestLookupGeminiRateLimit(t *testing.T) {
	p := llm.LookupGeminiRateLimit("models/gemini-3.5-flash-lite")
	if p.RPM != 15 || p.RPD != 500 || p.TPM != 250000 {
		t.Fatalf("unexpected 3.5-flash-lite limits: %+v", p)
	}
	pLegacy := llm.LookupGeminiRateLimit("gemini-2.5-flash")
	if pLegacy.RPM != 5 || pLegacy.RPD != 20 {
		t.Fatalf("unexpected 2.5-flash limits: %+v", pLegacy)
	}
}

func TestDoWithRetryOn429RespectsRetryAfter(t *testing.T) {
	limiter := llm.NewPacingLimiter(5 * time.Millisecond)
	attempts := 0
	res, err := llm.DoWithRetry(context.Background(), limiter, llm.RetryConfig{
		MaxRetries: 3,
		BaseDelay:  5 * time.Millisecond,
		MaxDelay:   50 * time.Millisecond,
		Jitter:     0,
	}, func(_ context.Context) (string, error) {
		attempts++
		if attempts < 2 {
			return "", &llm.HTTPStatusError{
				Provider:   "gemini",
				StatusCode: 429,
				Body:       "rate limited",
				RetryAfter: 10 * time.Millisecond,
			}
		}
		return "ok", nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res != "ok" || attempts != 2 {
		t.Fatalf("res=%q attempts=%d, want ok/2", res, attempts)
	}
}

func TestListGeminiModelsFiltersAndEnrichesLimits(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1beta/models" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"models": [
				{
					"name": "models/embedding-001",
					"displayName": "Embedding",
					"supportedGenerationMethods": ["embedContent"]
				},
				{
					"name": "models/gemini-2.5-flash",
					"displayName": "Gemini 2.5 Flash",
					"inputTokenLimit": 1048576,
					"outputTokenLimit": 65536,
					"supportedGenerationMethods": ["generateContent"]
				},
				{
					"name": "models/gemini-3.5-flash-lite",
					"displayName": "Gemini 3.5 Flash Lite",
					"inputTokenLimit": 1048576,
					"outputTokenLimit": 65536,
					"supportedGenerationMethods": ["generateContent"]
				}
			]
		}`))
	}))
	defer ts.Close()

	models, err := llm.ListModels(context.Background(), domain.LLMSettings{
		Provider: domain.LLMProviderGemini,
		APIKey:   "test-key",
		BaseURL:  ts.URL,
	})
	if err != nil {
		t.Fatalf("ListModels error: %v", err)
	}
	if len(models) != 2 {
		t.Fatalf("expected 2 generateContent models, got %d: %+v", len(models), models)
	}
	// Sorted by RPD desc -> 3.5-flash-lite (500) before 2.5-flash (20)
	if models[0].ID != "gemini-3.5-flash-lite" || models[0].RPD != 500 || models[0].RPM != 15 {
		t.Fatalf("unexpected first model: %+v", models[0])
	}
	if models[1].ID != "gemini-2.5-flash" || models[1].RPD != 20 || models[1].RPM != 5 {
		t.Fatalf("unexpected second model: %+v", models[1])
	}
}

func TestSanitizeGeminiSchema(t *testing.T) {
	schema, err := llm.ReflectSchema[domain.DiscoveryProposal]()
	if err != nil {
		t.Fatalf("ReflectSchema error: %v", err)
	}
	clean, ok := llm.SanitizeGeminiSchema(schema).(map[string]any)
	if !ok {
		t.Fatalf("expected map[string]any")
	}
	for _, forbidden := range []string{"$schema", "$id", "$defs", "additionalProperties"} {
		if _, exists := clean[forbidden]; exists {
			t.Fatalf("expected forbidden key %q stripped from root schema", forbidden)
		}
	}
	props, ok := clean["properties"].(map[string]any)
	if !ok || props["topics"] == nil {
		t.Fatalf("expected topics property preserved: %+v", clean)
	}
	topics, _ := props["topics"].(map[string]any)
	items, _ := topics["items"].(map[string]any)
	if _, exists := items["additionalProperties"]; exists {
		t.Fatalf("expected nested additionalProperties stripped from topics.items")
	}
}
