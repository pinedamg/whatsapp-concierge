# WhatsApp Concierge (v1)

Asistente personal autónomo y self-hosted para monitorear grupos ruidosos de WhatsApp, resumir hilos por categoría, proponer respuestas/eventos en Google Calendar y operar con un pipeline determinista de 4 niveles (Niveles 0–3) + *fall-safe* obligatorio.

---

## Arquitectura y Stack

- **Backend (`backend/`):** Go 1.27 (`CGO_ENABLED=0`), Arquitectura Hexagonal estricta (`internal/core/...` sin dependencias externas ni I/O), `modernc.org/sqlite` (WAL, pools escritor/lector separados), `goose/v3`, `maragu.dev/goqite` (batching + Undo de 5s en servidor), `tmaxmax/go-sse` (`sse.Joe` + heartbeat 25s), `hugot` (GoMLX puro Go, sin CGO), Tesseract 5.5 OCR (`os/exec`), `invopop/jsonschema`, adaptadores LLM para Gemini, OpenAI/compat, Anthropic (`2026-10-21`, sin `temperature`/`top_p`/`top_k`) y Ollama.
- **Frontend (`frontend/`):** Flutter (`material_ui`, `flutter_bloc`, `go_router`, `dio`, `fetch_client` + `http` para SSE con Bearer en Web, `flutter_secure_storage`, `SharedPreferencesAsync`, FCM opcional en Android). Solo **Android + Web** (Web embebido en el binario Go vía `//go:embed`).
- **Infra (`deploy/`, `.github/`, `Taskfile.yml`):** 2 contenedores (`whatsapp-concierge` en `debian:13-slim` no-root `10001:10001` + `devlikeapro/waha:2026.9` motor `GOWS`), listo para Docker Compose y Coolify / Traefik v3.

---

## Dónde están y cómo generar los archivos de Secrets

> **Nunca commitees secrets.** Todos estos archivos ya están excluidos en [.gitignore](.gitignore).

| Secret / Archivo | Ubicación | Obligatorio | Cómo obtenerlo / generarlo |
| :--- | :--- | :---: | :--- |
| Variables de entorno del stack | `deploy/.env` (copiar desde [deploy/.env.example](deploy/.env.example)) | **Sí** | `cp deploy/.env.example deploy/.env` |
| `APP_API_TOKEN` | En `deploy/.env` | **Sí** | `openssl rand -hex 32` (Bearer token para la API y la app Flutter) |
| `APP_ENCRYPTION_KEY` | En `deploy/.env` | **Sí** | `openssl rand -hex 32` (exactamente 64 chars hex = 32 bytes, cifra LLM keys y tokens OAuth con AES-256-GCM) |
| `WAHA_WEBHOOK_HMAC_KEY` | En `deploy/.env` | **Sí** | `openssl rand -hex 32` (valida `X-Webhook-Hmac` SHA-512 entre WAHA y el backend) |
| `WAHA_API_KEY_PLAIN` / `WAHA_API_KEY_HASH` | En `deploy/.env` | **Sí** (prod) | `PLAIN`: hex aleatorio que envía `whatsapp-concierge` en `X-Api-Key`. `HASH`: `sha512:<sha512(PLAIN)>` que valida WAHA |
| `WAHA_DASHBOARD_USERNAME` / `PASSWORD` | En `deploy/.env` | Recomendado | Credenciales persistidas del Dashboard/Swagger de WAHA (evita regeneración en cada reinicio) |
| `GOOGLE_OAUTH_CLIENT_ID` / `SECRET` / `REDIRECT_URL` | En `deploy/.env` | Opcional | Google Cloud Console → Credentials → OAuth 2.0 Client ID (Callback: `https://<tu-dominio>/api/v1/connections/calendar/callback`) |
| `firebase-service-account.json` | `secrets/firebase-service-account.json` (referenciar con `FCM_SERVICE_ACCOUNT_JSON=/app/secrets/firebase-service-account.json` y descomentar el volumen en `deploy/docker-compose.yml`) | Opcional | Firebase Console → Project Settings → Service accounts → Generate new private key |
| `google-services.json` | `frontend/android/app/google-services.json` | Opcional (solo push Android) | Firebase Console → Project Settings → Your apps → Android app |
| API Key del LLM (Gemini / OpenAI / Anthropic / Ollama) | Se guarda cifrada (AES-256-GCM) en SQLite (`app_settings`) | Opcional al arranque | Configurarla desde la app en **Onboarding** o **Settings → Proveedor IA** (o via `LLM_*` en `deploy/.env`) |

---

## Paso a paso: Configurar y Levantar la App

### Opción A — Docker Compose / Coolify (Recomendada)

1. **Preparar `deploy/.env`:**
   ```bash
   cp deploy/.env.example deploy/.env
   ```
   Completar como mínimo `GHCR_OWNER`, `APP_API_TOKEN`, `APP_ENCRYPTION_KEY`, `WAHA_API_KEY`, `WAHA_WEBHOOK_HMAC_KEY`.
   Para generar tres valores seguros rápido:
   ```bash
   openssl rand -hex 32  # APP_API_TOKEN
   openssl rand -hex 32  # APP_ENCRYPTION_KEY
   openssl rand -hex 32  # WAHA_WEBHOOK_HMAC_KEY
   ```

2. **(Opcional) Descargar modelo ML local** (`paraphrase-multilingual-MiniLM-L12-v2`) para scoring semántico Nivel 2:
   ```bash
   task models:download
   ```
   Si no se descarga, el backend arranca igual y usa el fallback determinista (keywords + regex + fechas).

3. **(Opcional) Habilitar Firebase Push (FCM):**
   - Guardar `firebase-service-account.json` en `./secrets/firebase-service-account.json`.
   - En `deploy/docker-compose.yml`, descomentar `- ../secrets:/app/secrets:ro`.
   - En `deploy/.env`, setear `FCM_SERVICE_ACCOUNT_JSON=/app/secrets/firebase-service-account.json` y `FCM_PROJECT_ID=<tu-project-id>`.

4. **Compilar imagen local o desplegar desde GHCR:**
   ```bash
   # Compilar Flutter Web y binario Go estático (si buildeás local)
   task frontend:build-web
   cd backend && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o ../deploy/server ./cmd/server && cd ..
   docker build -t ghcr.io/<tu-usuario>/whatsapp-concierge:latest deploy/

   # Levantar stack (whatsapp-concierge + waha)
   task compose:up
   ```

5. **Verificar salud:**
   ```bash
   curl -fsS http://localhost:8090/healthz
   ```
   *(Por defecto el `.env` local de este host usa `APP_PORT=8090`; en `.env.example` el default es `8080`.)*

6. **Iniciar sesión WAHA `default` (si es primer arranque):**
   ```bash
   docker exec whatsapp-concierge sh -c 'curl -sS -X POST -H "Content-Type: application/json" -H "X-Api-Key: $WAHA_API_KEY" -d "{\"name\":\"default\"}" http://waha:3000/api/sessions/start'
   ```

### Opción B — Desarrollo Local (sin Docker)

1. Exportar variables mínimas y levantar el backend:
   ```bash
   export APP_API_TOKEN=$(openssl rand -hex 32)
   export APP_ENCRYPTION_KEY=$(openssl rand -hex 32)
   export WAHA_WEBHOOK_HMAC_KEY=$(openssl rand -hex 32)
   export SQLITE_PATH=/tmp/concierge.db
   export WAHA_BASE_URL=http://localhost:3000
   cd backend && go run ./cmd/server
   ```
2. En otra terminal, correr Flutter Web o Android:
   ```bash
   cd frontend
   flutter run -d chrome
   # o para Android:
   # flutter run -d android
   ```

---

## Primer Uso (Flujo en la App)

1. **Server Setup:** Ingresar URL del backend (ej. `http://localhost:8080` o `https://concierge.tudominio.com`) y el `APP_API_TOKEN`.
2. **Onboarding (4 pasos):**
   - **WhatsApp:** Escanear el QR de WAHA. El indicador pasa a **Conectado** (verde).
   - **Proveedor de IA (omitible):** Elegir Gemini, OpenAI/compatible, Anthropic u Ollama, pegar API Key y tocar **Probar conexión**.
   - **Google Calendar (opcional):** Tocar **Vincular con Google** o **Omitir por ahora**.
   - **Push FCM (opcional, solo Android):** Tocar **Activar** o **Después**.
3. **Configuración (`Settings`):**
   - Crear **Categorías** (ej. *Colegio*, *Pádel*, *Familia*) con autonomía base: `autonomous`, `approval` o `summary_only`.
   - Agregar **Chats/Grupos** con **Refrescar lista de chats** y ventana de historial (`0–30` días, default `7`).
   - Revisar el **Descubrimiento asistido** (si hay historial y LLM configurado) y aprobar reglas / `custom_noise`.
   - Usar **Probar con historial** en cada regla para ejecutar un **Dry Run ($0)** (solo Niveles 0–2).
4. **Uso diario (`Dash`):**
   - Tab fijo **Pendientes** con acciones:
     - **Aprobar:** 1 toque + SnackBar de **Deshacer (5s)** respaldado en servidor vía `goqite`.
     - **Editar:** BottomSheet (mobile) / panel lateral (desktop) — guarda pares `before -> after` en memoria *few-shot*.
     - **Rechazar:** Chips opcionales (*No es evento*, *Duplicado*, *Ruido*).
   - Tabs dinámicos por categoría con filtros **Solo no leídos**, respuesta rápida citada y botón **Agendar igual**.
   - **Settings → Auditoría:** Traza completa (ruido Nivel 0 oculto por defecto con toggle) y memoria de correcciones.

---

## Cómo Probar la App

### Tests automáticos y Mutation Testing

```bash
# Backend: build estático, vet, tests con -race y gremlins (gate >= 70%)
cd backend
CGO_ENABLED=0 go build ./...
go vet ./...
CGO_ENABLED=0 go test -v ./...
go test -race ./...
~/go/bin/gremlins unleash ./internal/core/services

# Frontend: analyze, tests y mutation testing (por archivo para velocidad)
cd ../frontend
flutter analyze
flutter test
dart run mutation_test --format=html lib/features/settings/history_validator.dart

# Infra: validar Dockerfile, compose y workflows
cd ..
docker build --check deploy/
docker compose -f deploy/docker-compose.yml --env-file deploy/.env.example config > /dev/null
task --list
```

### Prueba E2E rápida con `curl` (API + Webhook HMAC)

```bash
export TOKEN="<APP_API_TOKEN>"
export HMAC="<WAHA_WEBHOOK_HMAC_KEY>"

# 1. Salud consolidada
curl -s -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/health | jq

# 2. Crear categoría
curl -s -X POST http://localhost:8080/api/v1/categories \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"Colegio","autonomy_mode":"approval","extra_instructions":""}' | jq

# 3. Simular webhook WAHA firmado con HMAC-SHA512
BODY='{"event":"message","payload":{"id":"msg-1","from":"12345@g.us","body":"Mañana a las 16hs es el cumple de Santi","timestamp":1766600000}}'
SIG=$(printf '%s' "$BODY" | openssl dgst -sha512 -hmac "$HMAC" -hex | awk '{print $2}')
curl -s -X POST http://localhost:8080/webhooks/waha \
  -H "Content-Type: application/json" \
  -H "X-Webhook-Hmac: $SIG" \
  -d "$BODY" | jq

# 4. Verificar stream SSE (keepalive cada 25s)
curl -N -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/events
```

### Backups SQLite

```bash
task db:backup
```
Genera un snapshot atómico con `VACUUM INTO` sin bloquear el pool WAL.
