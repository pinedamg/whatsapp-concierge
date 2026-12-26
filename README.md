<!-- readme-gen:start:hero -->
<div align="center">

<img src="docs/assets/hero-banner.svg" alt="WhatsApp Concierge Banner" width="100%" />

# WhatsApp Concierge

**Calm, self-hosted AI triage for noisy WhatsApp groups — with deterministic guardrails and Human-in-the-Loop approvals.**

</div>
<!-- readme-gen:end:hero -->

<!-- readme-gen:start:badges -->
<div align="center">

[![CI](https://github.com/pinedamg/whatsapp-concierge/actions/workflows/ci.yml/badge.svg)](https://github.com/pinedamg/whatsapp-concierge/actions/workflows/ci.yml)
[![Release](https://github.com/pinedamg/whatsapp-concierge/actions/workflows/release.yml/badge.svg)](https://github.com/pinedamg/whatsapp-concierge/actions/workflows/release.yml)
![Go 1.27](https://img.shields.io/badge/Go-1.27-00ADD8?style=flat-square&logo=go&logoColor=white)
![Flutter](https://img.shields.io/badge/Flutter-Android%20%2B%20Web-02569B?style=flat-square&logo=flutter&logoColor=white)
![SQLite WAL](https://img.shields.io/badge/SQLite-WAL%20%2B%20goqite-003B57?style=flat-square&logo=sqlite&logoColor=white)
![Self-Hosted](https://img.shields.io/badge/Deploy-Docker%20%2F%20Coolify-2496ED?style=flat-square&logo=docker&logoColor=white)

<br/>

<img src="https://skillicons.dev/icons?i=go,flutter,docker,sqlite,githubactions" alt="Tech Stack" />

</div>
<!-- readme-gen:end:badges -->

<!-- readme-gen:start:hook -->
WhatsApp Concierge monitors selected WhatsApp chats and groups, filters noise locally for `$0`, extracts actionable events and summaries with strict JSON-schema LLM calls, and routes outbound replies or Google Calendar events through safe approval cards with a 5-second server-backed Undo. Everything runs inside two self-hosted containers (Go backend with embedded Flutter Web + WAHA) and an optional Android APK with Obtainium auto-updates.
<!-- readme-gen:end:hook -->

<!-- readme-gen:start:features -->
## Features

<table>
  <tr>
    <td width="50%" valign="top">
      <h3>4-Level Deterministic Pipeline (0–3)</h3>
      <p>Filters greetings and custom noise in Go (Level 0), runs local Tesseract OCR on images (Level 1), scores keywords, regex, dates, and optional local MiniLM embeddings (Level 2), and calls the LLM only when warranted (Level 3).</p>
    </td>
    <td width="50%" valign="top">
      <h3>Human-in-the-Loop + 5s Server Undo</h3>
      <p>Every approval card previews the exact WhatsApp draft, date, time, location, rule attribution, and fall-safe reason before you tap Approve. Approvals enter a 5-second <code>goqite</code> Undo window before sending.</p>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <h3>WAHA Anti-Ban Human Emulation</h3>
      <p>Outbound replies follow <code>sendSeen</code>, reading pause, <code>startTyping</code>, length-proportional delay, <code>stopTyping</code>, and <code>sendText</code> with <code>reply_to</code>. Hard caps: 4 messages/hour per chat and 15s cooldown.</p>
    </td>
    <td width="50%" valign="top">
      <h3>Glass-Box Inspector ($0) &amp; Sandbox</h3>
      <p>Inspect chronological chat history styled like WhatsApp with Level 0 noise reasons, rule match scores, one-tap noise toggling, and a read-only What-If simulator before changing any live rule.</p>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <h3>Multi-Chat Batch Onboarding &amp; Discovery</h3>
      <p>Add multiple groups and direct chats to a category in one step with safe auto-discovery defaults (enabled for ≤ 3 chats). Discovery never proposes <code>autonomous</code> and provides a <code>$0</code> conflict preview.</p>
    </td>
    <td width="50%" valign="top">
      <h3>Self-Hosted Single Binary + Mobile</h3>
      <p>Static Go binary (<code>CGO_ENABLED=0</code>) with embedded Flutter Web UI, AES-256-GCM encrypted credentials at rest, optional Google Calendar OAuth with IANA timezone support, and Android APK + FCM push.</p>
    </td>
  </tr>
</table>
<!-- readme-gen:end:features -->

<!-- readme-gen:start:architecture -->
## Architecture

```mermaid
graph LR
  WA[WhatsApp] <--> WAHA[WAHA GOWS]
  WAHA -->|HMAC Webhook| API[Go API Server]
  API --> Q[SQLite WAL + goqite]
  Q --> L0[Level 0: Heuristic Filter]
  L0 --> L1[Level 1: Tesseract OCR]
  L1 --> L2[Level 2: Scorer + hugot ML]
  L2 --> L3[Level 3: Strict JSON LLM]
  L3 --> FS[Fall-Safe Gate]
  FS --> APP[Approval + 5s Undo]
  APP --> GCAL[Google Calendar]
  APP --> WAHA
  API -->|SSE + FCM| UI[Flutter Web + Android]
```

The backend uses strict Hexagonal Architecture (`backend/internal/core/` has zero framework or I/O imports). Outbound providers (LLM, Google Calendar, Firebase Cloud Messaging, and the local ML model) are optional at startup.
<!-- readme-gen:end:architecture -->

<!-- readme-gen:start:quickstart -->
## Quick Start

### Docker Compose / Coolify (Recommended)

1. Copy the environment template and fill in your generated secrets:

   ```bash
   cp deploy/.env.example deploy/.env
   ```

2. Generate required secrets (never commit `deploy/.env`):

   ```bash
   openssl rand -hex 32  # APP_API_TOKEN
   openssl rand -hex 32  # APP_ENCRYPTION_KEY (64 hex chars = 32 bytes)
   openssl rand -hex 32  # WAHA_WEBHOOK_HMAC_KEY
   ```

3. (Optional) Download the local multilingual ML model (`paraphrase-multilingual-MiniLM-L12-v2`):

   ```bash
   task models:download
   ```

4. Start the stack:

   ```bash
   task compose:up
   ```

5. Check health:

   ```bash
   curl -fsS http://localhost:8080/healthz
   ```

<details>
<summary>Local development (without Docker)</summary>

```bash
# Backend
export APP_API_TOKEN=$(openssl rand -hex 32)
export APP_ENCRYPTION_KEY=$(openssl rand -hex 32)
export WAHA_WEBHOOK_HMAC_KEY=$(openssl rand -hex 32)
export SQLITE_PATH=/tmp/concierge.db
export WAHA_BASE_URL=http://localhost:3000
cd backend && go run ./cmd/server

# Frontend (separate terminal)
cd frontend && flutter run -d chrome
```

</details>

<details>
<summary>Android APK &amp; Obtainium auto-updates</summary>

1. Create a release keystore and copy `frontend/android/key.properties.example` to `frontend/android/key.properties`.
2. (Optional) Place `google-services.json` in `frontend/android/app/` for FCM push notifications.
3. Build the signed release APK:

   ```bash
   task frontend:build-apk
   ```

4. For CI-published releases compatible with [Obtainium](https://github.com/ImranR98/Obtainium), set `ANDROID_KEYSTORE_BASE64`, `ANDROID_KEY_PROPERTIES`, and `GOOGLE_SERVICES_JSON_BASE64` as GitHub Actions secrets and push a `v*` tag.

</details>
<!-- readme-gen:end:quickstart -->

<!-- readme-gen:start:secrets -->
## Configuration & Secrets

All secret files are excluded by `.gitignore`. Never commit `.env`, keystores, or service accounts.

| Variable / File | Required | Purpose |
| :--- | :---: | :--- |
| `APP_API_TOKEN` | Yes | Bearer token authenticating Flutter Web/Android against `/api/v1/*` |
| `APP_ENCRYPTION_KEY` | Yes | 64 hex chars (32 bytes) for AES-256-GCM encryption of LLM keys & OAuth tokens |
| `WAHA_WEBHOOK_HMAC_KEY` | Yes | Shared secret verifying `X-Webhook-Hmac` (SHA-512) from WAHA |
| `WAHA_API_KEY_PLAIN` / `WAHA_API_KEY_HASH` | Prod | Plain key used by Go backend; `sha512:<hex>` hash enforced by WAHA |
| `APP_TIMEZONE` | Recommended | IANA timezone for Google Calendar events (e.g. `America/Argentina/Buenos_Aires`) |
| `GOOGLE_OAUTH_CLIENT_ID` / `SECRET` / `REDIRECT_URL` | Optional | Google Calendar OAuth 2.0 (set Consent Screen to **In production** to avoid 7-day token expiry) |
| `secrets/firebase-service-account.json` | Optional | Firebase Admin service account for Android FCM push |
| `frontend/android/app/google-services.json` | Optional | Firebase Android client config (compiled conditionally when present) |
| `LLM_PROVIDER` / `LLM_MODEL` / `LLM_API_KEY` | Optional | Initial LLM defaults (Gemini, OpenAI-compatible, Anthropic, Ollama); also editable in-app |
<!-- readme-gen:end:secrets -->

<!-- readme-gen:start:docs -->
## Documentation

| Document | Audience | Contents |
| :--- | :--- | :--- |
| [docs/USER_GUIDE.md](docs/USER_GUIDE.md) | Users (Spanish) | Onboarding, categories, batch chat onboarding, Discovery `$0` preview, Inspector, Sandbox, and operations |
| [AGENTS.md](AGENTS.md) | AI Agents & Devs | Canonical operating laws: HAI/NN/g standards, autonomy non-escalation, WAHA anti-ban sequence |
| [docs/AI_GUIDE.md](docs/AI_GUIDE.md) | AI Agents & LLMs | Hexagonal architecture map, REST/SSE contracts, strict JSON schemas, verification commands |
| [llms.txt](llms.txt) | LLM Context Loaders | Concise index of repository invariants, entrypoints, and documentation |
| [docs/gemini-rate-limits-and-backoff.md](docs/gemini-rate-limits-and-backoff.md) | Operators | Gemini rate-limit pacing and retry/backoff configuration |
<!-- readme-gen:end:docs -->

<!-- readme-gen:start:tree -->
## Directory Tree

```text
.
├── backend/                  # Go 1.27 hexagonal backend (CGO_ENABLED=0)
│   ├── cmd/server/           # Composition root & embedded tzdata
│   └── internal/
│       ├── core/             # domain/, ports/, services/ (zero I/O deps)
│       ├── adapters/         # inbound http+webui, outbound sqlite/waha/llm/calendar/fcm/ocr/sse
│       └── platform/         # config, aes-gcm crypto, logger, trace
├── frontend/                 # Flutter client (Android APK + embedded Web PWA)
│   ├── android/              # Conditional release signing & FCM plugin
│   ├── lib/core/             # API client, SSE, auth storage, models, repositories
│   └── lib/features/         # dash, settings, onboarding, audit
├── deploy/                   # Dockerfile, docker-compose.yml (Coolify/Traefik), .env.example
├── docs/                     # User guide, AI guide, rate-limit notes, assets
├── AGENTS.md                 # Non-negotiable AI & UX laws
├── llms.txt                  # Compact LLM repository index
└── Taskfile.yml              # Deterministic test/build/backup tasks
```
<!-- readme-gen:end:tree -->

<!-- readme-gen:start:health -->
## Repository Health

| Check | Status |
| :--- | :--- |
| CI Workflow (`.github/workflows/ci.yml`) | `██████████` 100% |
| Release & Obtainium APK Workflow | `██████████` 100% |
| Backend Tests & Race Detector (`go test -race`) | `██████████` 100% |
| Frontend Analyzer & Tests (`flutter test`) | `██████████` 100% |
| AI Operating Laws (`AGENTS.md` + `llms.txt`) | `██████████` 100% |
| License File | `░░░░░░░░░░` 0% (not yet specified) |
<!-- readme-gen:end:health -->

<!-- readme-gen:start:limits -->
## Non-Goals (v1)

- Multiple calendars per category
- Autonomous replies on imported history (`is_history = true`) or reconnect backlog (`is_reconnect_backlog = true`)
- iOS builds (Android + Web only)
- Heavy vector databases or n8n workflows
- Audio transcription (port reserved for future local `whisper.cpp`)
<!-- readme-gen:end:limits -->

<!-- readme-gen:start:contributing -->
## Verification

Run the same checks locally before opening changes:

```bash
cd backend && CGO_ENABLED=0 go vet ./... && go test -race -count=1 ./...
task frontend:test
```
<!-- readme-gen:end:contributing -->

<!-- readme-gen:start:footer -->
<div align="center">
  <img src="https://capsule-render.vercel.app/api?type=waving&color=0:0d1117,50:0f2922,100:10b981&height=120&section=footer" width="100%" alt="Footer wave" />
</div>
<!-- readme-gen:end:footer -->
