package llm_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"whatsapp-concierge/backend/internal/adapters/outbound/llm"
	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
)

func TestBuildPromptAndSchema(t *testing.T) {
	schema, err := llm.ReflectSchema[domain.LLMAnalysis]()
	if err != nil {
		t.Fatalf("ReflectSchema: %v", err)
	}
	if ap, ok := schema["additionalProperties"].(bool); !ok || ap {
		t.Fatalf("expected additionalProperties=false, got %v", schema["additionalProperties"])
	}

	sys, usr := llm.BuildPrompt(ports.LLMAnalyzeRequest{
		CategoryName:      "Colegio",
		ChatName:          "3ro A",
		RuleName:          "Cumpleaños",
		ExtraInstructions: "Extraer lugar",
		MessagesText:      "Cumple el sábado 16hs",
		RecentContext:     []string{"Acto viernes"},
		FewShotExamples: []domain.CorrectionMemory{
			{Kind: domain.CorrectionKindRejection, BeforeJSON: `{"title":"hola"}`, RejectionReason: ptr("noise")},
		},
	})
	if !strings.Contains(sys, "JSON") {
		t.Error("expected JSON instruction in system prompt")
	}
	if !strings.Contains(usr, "Cumple el sábado 16hs") || !strings.Contains(usr, "Acto viernes") || !strings.Contains(usr, "noise") {
		t.Errorf("prompt missing expected context: %s", usr)
	}
}

func TestAnthropicAdapterNoSamplingParamsAndStopReason(t *testing.T) {
	var capturedBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &capturedBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"stop_reason": "end_turn",
			"content": [{"type": "text", "text": "{\"title\":\"Cumple\",\"summary\":\"Sábado\",\"is_event\":true,\"date\":\"2026-12-28\",\"time\":\"16:00\",\"location\":\"\",\"suggested_reply\":\"Vamos!\",\"confidence\":0.9,\"reasoning\":\"ok\"}"}]
		}`))
	}))
	defer srv.Close()

	adapter := llm.NewAnthropicAdapter(domain.LLMSettings{
		Provider: domain.LLMProviderAnthropic,
		Model:    "claude-sonnet-4-5",
		APIKey:   "test-key",
		BaseURL:  srv.URL,
	})
	out, _, err := adapter.Analyze(context.Background(), ports.LLMAnalyzeRequest{MessagesText: "Cumple sábado"})
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	if out.Title != "Cumple" || out.Confidence != 0.9 {
		t.Fatalf("unexpected analysis: %+v", out)
	}
	for _, forbidden := range []string{"temperature", "top_p", "top_k"} {
		if _, exists := capturedBody[forbidden]; exists {
			t.Fatalf("Anthropic request MUST NOT include %s", forbidden)
		}
	}
}

func TestAnthropicAdapterRefusalAndTruncation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"stop_reason": "refusal", "content": []}`))
	}))
	defer srv.Close()

	adapter := llm.NewAnthropicAdapter(domain.LLMSettings{APIKey: "k", BaseURL: srv.URL})
	if _, _, err := adapter.Analyze(context.Background(), ports.LLMAnalyzeRequest{}); !errors.Is(err, domain.ErrLLMRefusal) {
		t.Fatalf("expected ErrLLMRefusal, got %v", err)
	}

	srvTrunc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"stop_reason": "max_tokens", "content": []}`))
	}))
	defer srvTrunc.Close()

	adapterTrunc := llm.NewAnthropicAdapter(domain.LLMSettings{APIKey: "k", BaseURL: srvTrunc.URL})
	if _, _, err := adapterTrunc.Analyze(context.Background(), ports.LLMAnalyzeRequest{}); !errors.Is(err, domain.ErrLLMTruncated) {
		t.Fatalf("expected ErrLLMTruncated, got %v", err)
	}
}

func TestUnconfiguredAdapter(t *testing.T) {
	gw := llm.NewFromSettings(domain.LLMSettings{})
	if _, _, err := gw.Analyze(context.Background(), ports.LLMAnalyzeRequest{}); !errors.Is(err, domain.ErrLLMNotConfigured) {
		t.Fatalf("expected ErrLLMNotConfigured, got %v", err)
	}
}

func ptr(s string) *string { return &s }
