# AGENTS.md — WhatsApp Concierge

Canonical operating laws for every AI agent or developer working on this repository.

---

## 1. Mandatory Pre-Implementation Research Law

Before designing, implementing, or modifying **any** of the following:
- AI / LLM behavior, prompts, schemas, scoring, discovery, or autonomy rules
- UX / UI flows, approval cards, notifications, previews, or user controls
- WhatsApp / WAHA integration, outbound messaging, presence, media, or webhooks

**You MUST first:**
1. Research authoritative guidance from industry leaders and primary docs:
   - **Google PAIR** (People + AI Research) — mental models, transparency, explainability, user agency.
   - **Microsoft Human-AI Interaction (HAI) Guidelines** — timing, relevance, correction, graceful failure, social norms.
   - **Nielsen Norman Group (NN/g)** — visibility of system status, user control & freedom, error prevention, recognition over recall.
   - **Mixed-Initiative / Human-in-the-Loop (HITL)** — shadow previews, evidence-beside-action, calibrated confidence, reversibility.
   - **WAHA official docs** (`waha.devlike.pro`) — anti-ban guidelines, human emulation, presence, rate limits, `@lid` handling.
2. Cross-check the `WhatsApp Concierge` NotebookLM notebook (`b28bcf8a-adce-47a2-ae54-d575d4b59889`) so every change aligns with `00 - Especificación Canónica`, `01 - Contratos`, and `02 - UX y User Journeys`.

Do not invent UX or autonomy patterns from intuition when established HAI/WAHA standards exist.

---

## 2. Proactive Non-Destructive AI Laws

1. **Safe Defaults & Autonomy Non-Escalation**
   - Discovery (`RunDiscovery`) **never** suggests `autonomous`. It respects `category.autonomy_mode` and only proposes `summary_only` or `approval` (never higher).
   - A rule may **lower** effective autonomy below Category/Chat (`autonomous` -> `approval` -> `summary_only`). A rule must **never** escalate autonomy above the parent Category/Chat without explicit user override.
   - Imported history (`is_history = true`) and reconnect backlog (`is_reconnect_backlog = true`) **never** execute autonomous actions.

2. **Evidence-Beside-Action & Shadow Previews**
   - Every `ApprovalCard` must show the exact outbound impact **before** the user taps Approve:
     - Exact WhatsApp reply draft (`reply_text`) and target context.
     - Calendar event date, time, location, and an inline toggle (`calendar_enabled`).
     - Human-readable attribution: triggered rule name and localized `fall_safe_reason`.
   - Zero raw internal enum keys or numeric noise scores on main triage cards.

3. **Reversibility & Partial-Failure Safety**
   - Approvals use the server-backed 5-second Undo window (`goqite`, `undo_pending`).
   - Operations must be idempotent: re-applying a discovery proposal must not duplicate rules.
   - Partial execution safety: if Google Calendar succeeds (`calendar_event_id != ""`) and WhatsApp send fails, preserve `calendar_event_id` on the thread and degrade the approval with `calendar_enabled: false` so retrying/approving never creates a duplicate Calendar event.

4. **Local Non-Destructive Actions First**
   - Prefer zero-external-risk helpers before sending messages to groups:
     - Copy payment alias / CBU detected in chat text.
     - Open/copy event location.
     - Schedule locally to Google Calendar without replying to the group.

5. **Graduated Autonomy (Trust Ladder)**
   - New rules start conservatively (`summary_only` or `approval`).
   - Only suggest promoting an `approval` rule to `autonomous` after **>= 5 consecutive unedited executed approvals** with no intervening rejection or edit (`correction_memory`).
   - Suggestions must be subtle and dismissible — never blocking modals.

6. **Discovery Disjointness & $0 Dry-Run Preview**
   - `keywords` and `noise_examples` must be strictly disjoint sets.
   - Attendance/confirmation/payment phrases (`"Yo estoy"`, `"Voy"`, `"Me sirve"`, `"Enviado"`, `"Confirmo"`) are **never** noise.
   - Provide a $0 deterministic preview (`Level 0` + `Level 2`, no LLM) showing matched counts and keyword/noise conflicts before applying rules.

---

## 3. WAHA Anti-Ban & Human Emulation Laws

Based on official WAHA (`devlikeapro/waha`) documentation:

1. **Mandatory Outbound Human Sequence**
   Every outbound text message (`SendText`) must execute:
   1. Per-chat rate-limit check (fail fast with `ErrRateLimited` if exceeded).
   2. `POST /api/sendSeen` (mark chat read).
   3. Jittered reading pause (`800ms–1800ms`).
   4. `POST /api/startTyping` (show typing indicator).
   5. Dynamic typing delay proportional to message length (`55ms/char` ± 25% jitter, clamped to `1500ms–7500ms`).
   6. `POST /api/stopTyping` (clear typing indicator).
   7. `POST /api/sendText` with `reply_to` set to the WAHA message ID (`waha_message_id`) whenever replying to a thread message.

2. **Rate Caps & Anti-Spam**
   - Max **4 outbound messages per chat per rolling hour**.
   - Minimum **15 seconds** cooldown between outbound messages to the same chat.
   - Never cold-initiate conversations outside monitored chats.

3. **Presence, Identifiers & Media**
   - Treat `chatId` as an opaque identifier (`@lid`, `@g.us`, `@c.us`). Never rewrite or strip suffixes when calling WAHA.
   - Keep `WAHA_PRESENCE_AUTO_ONLINE_DURATION_SECONDS=90` so the session naturally drops offline like WhatsApp Web.
   - Only download allowed image MIME types (`image/jpeg`, `image/png`, `image/webp`).

---

## 4. Architecture & Language Conventions

- **Backend:** Strict Hexagonal Go (`CGO_ENABLED=0`) — `internal/core/domain/`, `ports/`, `services/` have zero framework/I/O dependencies.
- **Language:** Strict **English** in code, domain, SQL, env vars, and REST/SSE APIs. **Spanish** strictly in UI copy and user-facing messages.
- **Strict JSON Schemas:** Never add `omitempty` tags to `domain.LLMAnalysis` or `domain.DiscoveryProposal`.
- **Verification:** Run `go vet ./... && go test -race -count=1 ./...` in `backend/`, and analyzer/tests in `frontend/` before finishing changes.
- **Security:** Never print or commit secrets (`deploy/.env`, `secrets/*`). Always use `sudo -A` if root is required.
