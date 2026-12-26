# Guía de Usuario — WhatsApp Concierge

Esta guía explica cómo configurar y usar **WhatsApp Concierge** en el día a día desde Android o la Web embebida.

---

## 1. Primer arranque (Onboarding)

Al abrir la app por primera vez:

1. **Servidor y Token:** ingresá la URL **HTTPS** de tu backend y el `APP_API_TOKEN` configurado en `deploy/.env`.
2. **WhatsApp (WAHA):** escaneá el código QR desde *WhatsApp → Dispositivos vinculados*.
3. **Proveedor de IA (LLM):** elegí tu proveedor (Gemini, OpenAI-compatible, Anthropic u Ollama), cargá tu API key y probá la conexión. Las keys se guardan cifradas con AES-256-GCM en SQLite.
4. **Google Calendar (opcional):** vinculá tu cuenta con OAuth para agendar eventos detectados.
5. **Notificaciones Push (opcional, solo Android):** si compilaste el APK con `google-services.json`, permití las notificaciones para recibir alertas en segundo plano.

---

## 2. Categorías, Chats y Reglas

La estructura es **`Categoría → Chats (1..N) → Reglas`**:

- **Categoría:** agrupa varios chats y grupos bajo un mismo tema (por ejemplo: *"Chicos Salidas"* o *"Padel"*). Define el modo de autonomía por defecto:
  - `summary_only` (*Solo resumen*): solo resume en su pestaña del Dashboard.
  - `approval` (*Aprobación*): crea tarjetas en **Pendientes** antes de enviar o agendar.
  - `autonomous` (*Autónomo*): ejecuta directamente si pasa todos los chequeos *fall-safe*.
- **Chats monitoreados:**
  - Podés agregar **múltiples grupos y chats directos a la vez** con multiselección desde *Ajustes → Chats monitoreados → Agregar*.
  - La selección persiste al cambiar entre las pestañas **Grupos** y **Directos**.
  - El checkbox **Analizar historial automáticamente** se activa por defecto cuando seleccionás hasta 3 chats y elegís días de historial `> 0`.
- **Reglas:** pertenecen a una categoría y definen palabras clave, patrones regex, detección de fecha/hora, acción máxima, campos obligatorios y umbral de confianza. Una regla puede **bajar** la autonomía respecto a su categoría, nunca escalarla.

---

## 3. Discovery y Preview `$0`

Cuando se analiza el historial de un chat:

- Discovery propone tópicos y ejemplos de ruido usando el LLM **sin** sugerir nunca `autonomous`.
- Antes de aplicar la propuesta podés:
  - Editar nombre, acción, keywords e instrucciones de cada tópico.
  - Ver conflictos entre keywords y frases de ruido (y quitarlos con 1 toque).
  - Ejecutar la **previsualización `$0`** (Niveles 0 + 2, sin costo de LLM) para validar cuántas coincidencias genera cada regla.
- Al guardar, las reglas se crean de forma idempotente y el historial importado queda marcado como `is_history = true` (nunca dispara acciones autónomas).

---

## 4. Dashboard y Aprobaciones

- **Pendientes:** muestra cada acción propuesta con su borrador exacto de WhatsApp, fecha, hora, lugar, toggle de Calendar, regla disparada y motivo localizado de *fall-safe*.
- **Deshacer (5 segundos):** al aprobar, el servidor entra en una ventana `undo_pending` de 5 segundos antes de enviar el mensaje o crear el evento.
- **Acciones locales no destructivas:** copiar alias/CBU detectado en el chat o agendar solo en Calendar sin responder al grupo.
- **Pestañas por categoría:** reúnen todos los hilos de todos los chats asignados en un solo feed con filtro *Solo no leídos*.

---

## 5. Inspector Glass-Box (`$0`) y Simulador Sandbox

Desde *Ajustes → Chats monitoreados → Inspeccionar* (o desde el estado vacío de una categoría):

- Ves el historial estilo WhatsApp anotado en tiempo real por el filtro Nivel 0 y el scorer Nivel 2 (`$0`).
- Podés marcar o quitar frases de ruido con 1 toque.
- El compositor inferior permite escribir un mensaje ficticio y probar:
  - **Probar (`$0`):** evalúa ruido, regla coincidente y puntaje.
  - **Simular tarjeta con IA:** genera una vista previa *read-only* sin persistir ni enviar nada.

---

## 6. Operación continua y actualizaciones

- **Google Calendar OAuth:** en Google Cloud Console → *OAuth consent screen*, pasá la app de **Testing** a **In production**. Para uso personal no requiere verificación y evita que el `refresh_token` caduque cada 7 días.
- **Timezone:** definí `APP_TIMEZONE` (por defecto `America/Argentina/Buenos_Aires`) en `deploy/.env` para que los eventos se agenden en tu hora local.
- **WAHA:** `WHATSAPP_RESTART_ALL_SESSIONS=true` ya está configurado en `deploy/docker-compose.yml` para reconectar la sesión al reiniciar el contenedor.
- **Auto-update Android (Obtainium):** instalá **Obtainium** y agregá la URL del repositorio en GitHub para recibir actualizaciones firmadas de los Releases `v*` sin perder la sesión local.
