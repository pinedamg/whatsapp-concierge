---
title: "Límites de Tasa (Rate Limits) y Estrategia de Backoff para Gemini API"
doc_type: reference
status: active
updated: 2026-12-25
---

# Límites de Tasa (Rate Limits) y Estrategia de Backoff para Gemini API

**Fecha:** 2026-12-25  
**Referencias Oficiales:**
- [Google AI Studio Rate Limits (Markdown)](https://aistudio.google.com/docs/rate-limits.md)
- [Consola de límites activos en AI Studio](https://aistudio.google.com/rate-limit?timeRange=last-28-days)

**Alcance:** WhatsApp Concierge v1 — `backend/internal/adapters/outbound/llm/` (`rate_limiter.go`, `gemini.go`, `models.go`)

---

## 1. Dimensiones de Rate Limiting en Gemini API

Google AI Studio y la Gemini API evalúan el consumo en tres dimensiones simultáneas a nivel de **proyecto** (no por API Key individual):

| Dimensión | Sigla | Descripción | Comportamiento al Exceder |
| :--- | :---: | :--- | :--- |
| **Requests por Minuto** | **RPM** | Límite de llamadas HTTP en ventana móvil de 60 segundos. | Error HTTP `429 RESOURCE_EXHAUSTED`. |
| **Tokens por Minuto** | **TPM** | Volumen de tokens de entrada (incluye *cached input tokens* en ratio 1:1) procesados por minuto. | Error HTTP `429 RESOURCE_EXHAUSTED`. |
| **Requests por Día** | **RPD** | Límite diario de peticiones. Se resetea a medianoche hora del Pacífico (PT). | Error HTTP `429 RESOURCE_EXHAUSTED`. |

Además, modelos experimentales/preview tienen límites más estrictos, y capacidades especiales (generación de imágenes `IPM`, *grounding* con Search 1,500 RPD) tienen cuotas propias.

---

## 2. Tiers de Uso y Límites por Gasto (Actualizado Dic 2026)

### 2.1. Calificación de Usage Tiers (Prepay vs Postpay)

| Usage Tier | Calificación Prepay | Calificación Postpay | Tope de Facturación |
| :--- | :--- | :--- | :--- |
| **Free** | Proyecto activo o *free trial* (algunos requieren verificación). | Igual que Prepay. | N/A |
| **Tier 1** | Facturación vinculada + compra Prepay mínima (usual $5). | Cuenta de facturación activa vinculada. | $250 |
| **Tier 2** | $100 agregados a saldo Prepay (sin espera). | $100 pagados + 3 días desde el primer pago. | $2,000 |
| **Tier 3** | $1,000 agregados a saldo Prepay (sin espera). | $1,000 pagados + 30 días desde el primer pago. | $20,000 – $100,000+ |

### 2.2. Spend-Based Rate Limits (Ventana móvil de 10 minutos)

| Usage Tier | Límite de gasto cada 10 minutos |
| :--- | :--- |
| **Free** | N/A |
| **Tier 1** | $10 |
| **Tier 2** | $200 |
| **Tier 3** | $200 |

- Los tokens de entrada con *cache hit* (`cached_content_token_count` / `total_cached_tokens`) cuentan al costo con descuento hacia el límite de gasto, pero **1:1** hacia TPM.

---

## 3. Matriz de Modelos de Texto Estructurado (Free Tier Auditado)

> Los límites reales exactos de tu proyecto se ven siempre en [aistudio.google.com/rate-limit](https://aistudio.google.com/rate-limit?timeRange=last-28-days) porque la API `/v1beta/models` devuelve `inputTokenLimit`/`outputTokenLimit` pero no expone RPM/RPD por proyecto.

| Modelo | RPM | TPM | RPD | Intervalo Mín. (Pacing) | Rol en WhatsApp Concierge |
| :--- | :---: | :---: | :---: | :---: | :--- |
| **`gemini-3.5-flash-lite`** | **15** | **250K** | **500** | **4.5s** | **Modelo Principal Recomendado** (25× cuota diaria vs 2.5 Flash) |
| **`gemini-3.1-flash-lite`** | **15** | **250K** | **500** | **4.5s** | Fallback Tier 1 |
| **`gemini-2.5-flash-lite`** | **10** | **250K** | **20** | **6.5s** | Fallback Tier 2 (RPD limitado) |
| **`gemini-2.5-flash`** | **5** | **250K** | **20** | **13.0s** | Fallback Legacy (solo 20 RPD en Free Tier) |

---

## 4. Implementación en Backend (`backend/internal/adapters/outbound/llm/`)

### 4.1. Pacing Proactivo (`PacingLimiter` en `rate_limiter.go`)
- Calcula el intervalo mínimo dinámico por modelo:
  $$\text{MinInterval} = \frac{60\text{s}}{\text{RPM}_{\text{modelo}}} + 500\text{ms}$$
  - `gemini-3.5-flash-lite` / `3.1-flash-lite`: **4.5s**
  - `gemini-2.5-flash-lite`: **6.5s**
  - `gemini-2.5-flash`: **13.0s**
- `Wait(ctx)` serializa el turno respetando `ctx.Done()`.
- `Penalize(d)` empuja la ventana global cuando llega un `429`, evitando que las siguientes llamadas choquen contra la misma ventana saturada.

### 4.2. Backoff Reactivo con Jitter (`DoWithRetry`)
- Reintentos ante HTTP **`429`** (Rate Limit / Quota) y **`503`** (High Demand):
  - Hasta **5 intentos**.
  - Espera exponencial: $T_i = \min(60\text{s},\; 4\text{s} \times 2^i) + \text{jitter}(0..500\text{ms})$.
  - Respeta la cabecera HTTP **`Retry-After`** (segundos) si Google la devuelve.

### 4.3. Listado Dinámico de Modelos (`POST /api/v1/settings/llm/models`)
- Consulta `GET /v1beta/models?key=<API_KEY>` (o `/v1/models` en OpenAI/Anthropic, `/api/tags` en Ollama).
- Filtra modelos de Gemini con `supportedGenerationMethods` incluyendo `generateContent`.
- Enriquece cada modelo con `input_token_limit`, `output_token_limit`, `rpm`, `tpm`, `rpd` y `limits_note`.
- Si la API Key es inválida, retorna HTTP `502` con el mensaje del proveedor (sirve también como verificación instantánea de la key).
