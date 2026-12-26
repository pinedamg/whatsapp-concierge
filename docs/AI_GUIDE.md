# AI Agent & Architecture Guide — WhatsApp Concierge

Technical reference for AI coding agents and LLM tools working in this repository. For mandatory behavioral, UX, and anti-ban laws, read [`AGENTS.md`](../AGENTS.md) first.

---

## 1. Repository Layout

- **`backend/`** — Go `1.27` module (`whatsapp-concierge/backend`), compiled with `CGO_ENABLED=0`.
  - `cmd/server/main.go`: composition root, SQLite WAL setup, embedded `tzdata`, dynamic LLM holder, worker & HTTP server startup.
  - `internal/core/domain/`: entities, constants, errors (`LLMAnalysis`, `DiscoveryProposal` — **no `omitempty` tags allowed**).
  - `internal/core/ports/`: repository and gateway interfaces (zero framework imports).
  - `internal/core/services/`: `BatchWorker`, `HeuristicFilter` (Level 0), `DeterministicScorer` (Level 2), `PipelineService` (Levels 2–3 + fall-safe), `ApprovalService` (5s Undo), `DiscoveryService` (safe sanitization + `$0` preview), `DryRunService`, `SandboxService`, `HealthService`.
  - `internal/adapters/inbound/http/`: REST API v1, WAHA HMAC-SHA512 webhook, SSE broker endpoint, embedded Flutter Web (`webui/dist`).
  - `internal/adapters/outbound/`: `sqlite` (writer/reader split pools + `goose` migrations + `goqite`), `waha` (GOWS client + anti-ban sequence), `llm` (Gemini, OpenAI-compat, Anthropic, Ollama), `calendar` (Google OAuth2 with encrypted token persistence + IANA timezone), `fcm`, `ocr` (Tesseract), `classifier` (`hugot`), `sse`.
- **`frontend/`** — Flutter client targeting Android APK + embedded Web PWA.
  - `lib/core/`: `api_endpoints.dart`, `api_client.dart`, `sse_client.dart`, `auth_storage.dart`, `config_models.dart`, `config_repository.dart` (+ `config_repository_chats.dart` mixin).
  - `lib/features/`: `dash`, `settings` (including batch chat picker `add_chat_dialog.dart`, `discovery_dialog.dart`, `chat_inspector_page.dart`, `sandbox_simulator_panel.dart`), `onboarding`, `audit`.
- **`deploy/`** — `Dockerfile`, `docker-compose.yml` (Coolify/Traefik v3 SSE labels, `WHATSAPP_RESTART_ALL_SESSIONS=true`), `.env.example`.

---

## 2. Key REST Endpoints (`/api/v1/*`, Bearer `APP_API_TOKEN`)

- **Public:** `GET /healthz`, `POST /webhooks/waha` (HMAC-SHA512 `X-Webhook-Hmac`), `GET /api/v1/connections/calendar/callback`.
- **Health & SSE:** `GET /api/v1/health`, `GET /api/v1/events`.
- **Dashboard & Threads:** `GET /api/v1/dash/pending`, `GET /api/v1/dash/categories/{id}/threads`, `GET /api/v1/threads/{id}/messages`, `POST /api/v1/threads/{id}/{reply,read,schedule}`.
- **Approvals:** `POST /api/v1/approvals/{id}/{approve,undo,reject}`, `PATCH /api/v1/approvals/{id}`.
- **Config:**
  - `GET/POST /api/v1/categories`, `PATCH/DELETE /api/v1/categories/{id}`.
  - `GET/POST /api/v1/chats`, `POST /api/v1/chats/batch` (idempotent batch creation with `auto_discover`), `PATCH/DELETE /api/v1/chats/{id}`, `POST /api/v1/chats/refresh`.
  - `POST /api/v1/chats/{id}/discovery/{retry,preview,apply}`.
  - `GET /api/v1/chats/{id}/messages`, `POST /api/v1/chats/{id}/sandbox/simulate`.
  - `GET/POST /api/v1/rules`, `PATCH/DELETE /api/v1/rules/{id}`, `POST /api/v1/rules/{id}/dry-run`.
- **Connections & Settings:** `/api/v1/settings/llm{,/test,/models}`, `/api/v1/connections/waha/qr`, `/api/v1/connections/calendar/auth-url`, `/api/v1/devices/fcm-token`.
- **Audit:** `GET /api/v1/audit`, `GET /api/v1/corrections`, `DELETE /api/v1/corrections/{id}`.

---

## 3. Non-Negotiable Invariants

1. **Autonomy non-escalation:** `Discovery` never suggests `autonomous`. Rules may only lower autonomy (`autonomous` → `approval` → `summary_only`). Imported history and reconnect backlog never execute autonomous actions.
2. **Strict JSON schemas:** Never add `omitempty` to `domain.LLMAnalysis` or `domain.DiscoveryProposal`.
3. **Partial execution safety:** If Google Calendar creation succeeds and WhatsApp send fails, preserve `calendar_event_id` on the thread and degrade the approval with `calendar_enabled: false`.
4. **WAHA anti-ban sequence:** `rate-limit check → sendSeen → jittered pause → startTyping → length delay → stopTyping → sendText(reply_to)`. Treat `chatId` (`@lid`, `@g.us`, `@c.us`) as opaque.
5. **Language split:** Strict English in code, domain, SQL, env vars, and REST/SSE APIs. Spanish strictly in UI copy and user-facing strings.
6. **Secrets hygiene:** Never print, log, or commit `deploy/.env`, `secrets/*`, `key.properties`, `google-services.json`, or `*.jks`/`*.keystore`.

---

## 4. Verification Commands

```bash
# Backend (module lives in backend/, not repo root)
cd backend && CGO_ENABLED=0 go vet ./... && go test -race -count=1 ./...

# Frontend
task frontend:test
# or: cd frontend && flutter analyze && flutter test
```
