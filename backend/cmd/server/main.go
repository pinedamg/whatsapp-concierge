package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"
	_ "time/tzdata"

	httpapi "whatsapp-concierge/backend/internal/adapters/inbound/http"
	"whatsapp-concierge/backend/internal/adapters/outbound/calendar"
	"whatsapp-concierge/backend/internal/adapters/outbound/classifier"
	"whatsapp-concierge/backend/internal/adapters/outbound/fcm"
	"whatsapp-concierge/backend/internal/adapters/outbound/llm"
	"whatsapp-concierge/backend/internal/adapters/outbound/ocr"
	"whatsapp-concierge/backend/internal/adapters/outbound/sqlite"
	ssebroker "whatsapp-concierge/backend/internal/adapters/outbound/sse"
	"whatsapp-concierge/backend/internal/adapters/outbound/waha"
	"whatsapp-concierge/backend/internal/core/domain"
	"whatsapp-concierge/backend/internal/core/ports"
	"whatsapp-concierge/backend/internal/core/services"
	"whatsapp-concierge/backend/internal/platform/config"
	"whatsapp-concierge/backend/internal/platform/crypto"
	"whatsapp-concierge/backend/internal/platform/logger"
	"whatsapp-concierge/backend/internal/platform/trace"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		logger.New(os.Stdout, slog.LevelInfo).Error("config load failed", "err", err)
		os.Exit(1)
	}
	log := logger.New(os.Stdout, config.ParseLogLevel(cfg.LogLevel))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	box, err := crypto.NewBox(cfg.AppEncryptionKey)
	if err != nil {
		log.Error("crypto init failed", "err", err)
		os.Exit(1)
	}

	db, err := sqlite.Open(ctx, cfg.DBPath)
	if err != nil {
		log.Error("sqlite open failed", "err", err)
		os.Exit(1)
	}
	defer func() { _ = db.Close() }()

	// Repositories
	catRepo := sqlite.NewCategoryRepo(db)
	chatRepo := sqlite.NewChatRepo(db)
	ruleRepo := sqlite.NewRuleRepo(db)
	batchRepo := sqlite.NewBatchRepo(db)
	msgRepo := sqlite.NewMessageRepo(db)
	threadRepo := sqlite.NewThreadRepo(db)
	approvalRepo := sqlite.NewApprovalRepo(db)
	auditRepo := sqlite.NewAuditRepo(db)
	correctionRepo := sqlite.NewCorrectionRepo(db)
	settingsRepo := sqlite.NewSettingsRepo(db)
	fcmRepo := sqlite.NewFCMTokenRepo(db)
	queue := sqlite.NewQueueAdapter(db)

	// Outbound gateways (FCM, Calendar, and ML model are 100% optional at startup)
	wahaClient := waha.NewClient(cfg.WAHABaseURL, cfg.WAHAAPIKey)
	ocrGW := ocr.NewTesseractOCR(cfg.OCRBinary)
	calGW := calendar.NewGoogleCalendarAdapter(cfg.GoogleClientID, cfg.GoogleClientSecret, cfg.GoogleRedirectURL, settingsRepo, box)
	if err := calGW.SetTimezone(cfg.Timezone); err != nil {
		log.Warn("invalid APP_TIMEZONE, falling back to UTC", "tz", cfg.Timezone, "err", err)
	}
	pushGW, err := fcm.NewSender(ctx, cfg.FCMCredentialsFile, cfg.FCMProjectID, fcmRepo)
	if err != nil {
		log.Warn("fcm initialization failed, running disabled", "err", err)
		pushGW = fcm.NoOpSender{}
	}
	if !cfg.HasGoogleCalendar() {
		log.Warn("google calendar credentials missing, running unlinked")
	}
	if !cfg.HasFCM() {
		log.Warn("fcm credentials missing, running disabled")
	}

	clf := classifier.NewHugotClassifier(cfg.MLModelDir)
	defer func() { _ = clf.Close() }()
	if !clf.IsLoaded() {
		log.Warn("local ml model not loaded, running with deterministic fallback", "model_dir", cfg.MLModelDir)
	}

	sse := ssebroker.NewBroker()

	// Dynamic LLM settings holder backed by AES-256-GCM encrypted app_settings.
	var llmMu sync.RWMutex
	currentLLMSettings := loadInitialLLMSettings(ctx, cfg, settingsRepo, box)
	currentLLM := llm.NewFromSettings(currentLLMSettings)
	getLLM := func() ports.LLMGateway {
		llmMu.RLock()
		defer llmMu.RUnlock()
		return currentLLM
	}
	getLLMSettings := func(_ context.Context) domain.LLMSettings {
		llmMu.RLock()
		defer llmMu.RUnlock()
		return currentLLMSettings
	}
	saveLLMSettings := func(saveCtx context.Context, next domain.LLMSettings) error {
		llmMu.Lock()
		defer llmMu.Unlock()
		if strings.TrimSpace(next.APIKey) == "" {
			next.APIKey = currentLLMSettings.APIKey
		}
		raw, err := json.Marshal(next)
		if err != nil {
			return err
		}
		enc, err := box.Encrypt(string(raw))
		if err != nil {
			return err
		}
		if err := settingsRepo.SetEncrypted(saveCtx, domain.SettingLLMConfig, enc); err != nil {
			return err
		}
		currentLLMSettings = next
		currentLLM = llm.NewFromSettings(next)
		return nil
	}

	// Core services
	filter := services.NewHeuristicFilter()
	scorer := services.NewDeterministicScorer(clf)
	batchWorker := services.NewBatchWorker(chatRepo, batchRepo, msgRepo, auditRepo, queue, filter, trace.NewID)
	batchWorker.SetMediaOCR(wahaClient, ocrGW)
	pipelineSvc := services.NewPipelineService(services.PipelineDeps{
		Categories:  catRepo,
		Chats:       chatRepo,
		Rules:       ruleRepo,
		Batches:     batchRepo,
		Messages:    msgRepo,
		Threads:     threadRepo,
		Approvals:   approvalRepo,
		Audits:      auditRepo,
		Corrections: correctionRepo,
		Queue:       queue,
		Scorer:      scorer,
		LLM:         getLLM,
		WAHA:        wahaClient,
		Calendar:    calGW,
		Push:        pushGW,
		Events:      sse,
		SessionName: cfg.WAHASession,
		NewID:       trace.NewID,
	})
	approvalSvc := services.NewApprovalService(approvalRepo, threadRepo, chatRepo, correctionRepo, queue, wahaClient, calGW, sse, cfg.WAHASession, trace.NewID)
	discoverySvc := services.NewDiscoveryService(chatRepo, msgRepo, ruleRepo, getLLM, sse, trace.NewID)
	discoverySvc.SetHistorySource(wahaClient, cfg.WAHASession)
	discoverySvc.SetCategoryRepo(catRepo)
	discoverySvc.SetPreviewEngines(filter, scorer)
	dryRunSvc := services.NewDryRunService(ruleRepo, chatRepo, msgRepo, filter, scorer)
	sandboxSvc := services.NewSandboxService(chatRepo, catRepo, ruleRepo, msgRepo, filter, scorer, getLLM)
	sandboxSvc.SetMetadataResolver(wahaClient, cfg.WAHASession)
	healthSvc := services.NewHealthService(wahaClient, getLLM, calGW, pushGW, cfg.WAHASession)

	// Background goqite runners
	go runQueueLoop(ctx, log, db, "batches", func(jCtx context.Context, jobID, body string) error {
		return pipelineSvc.ProcessBatch(jCtx, body, jobID, trace.NewID())
	})
	go runQueueLoop(ctx, log, db, "approvals", func(jCtx context.Context, _, body string) error {
		_, err := approvalSvc.ExecuteApproved(jCtx, body)
		return err
	})
	go runQueueLoop(ctx, log, db, "discovery", func(jCtx context.Context, _, body string) error {
		_, err := discoverySvc.RunDiscovery(jCtx, body)
		return err
	})

	apiSrv := httpapi.NewServer(httpapi.ServerDeps{
		Logger:             log,
		AppAPIToken:        cfg.AppAPIToken,
		WAHAWebhookHMACKey: cfg.WAHAWebhookHMACKey,
		SessionName:        cfg.WAHASession,
		Categories:         catRepo,
		Chats:              chatRepo,
		Rules:              ruleRepo,
		Threads:            threadRepo,
		Messages:           msgRepo,
		Approvals:          approvalRepo,
		Audits:             auditRepo,
		Corrections:        correctionRepo,
		Settings:           settingsRepo,
		FCMTokens:          fcmRepo,
		Queue:              queue,
		Box:                box,
		WAHA:               wahaClient,
		Calendar:           calGW,
		Push:               pushGW,
		Events:             sse,
		SSE:                sse,
		Health:             healthSvc,
		BatchWorker:        batchWorker,
		ApprovalSvc:        approvalSvc,
		DiscoverySvc:       discoverySvc,
		DryRunSvc:          dryRunSvc,
		SandboxSvc:         sandboxSvc,
		GetLLM:             getLLM,
		GetLLMSettings:     getLLMSettings,
		SaveLLMSettings:    saveLLMSettings,
	})

	httpSrv := &http.Server{
		Addr:    cfg.ListenAddr,
		Handler: apiSrv,
		// WriteTimeout is 0 so SSE streams remain open indefinitely.
		WriteTimeout: 0,
		ReadTimeout:  30 * time.Second,
	}

	go func() {
		log.Info("server starting", "addr", cfg.ListenAddr, "session", cfg.WAHASession)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("http server error", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	log.Info("shutting down gracefully")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = sse.Shutdown(shutdownCtx)
	_ = httpSrv.Shutdown(shutdownCtx)
}

func runQueueLoop(ctx context.Context, log *slog.Logger, db *sqlite.DB, kind string, fn func(context.Context, string, string) error) {
	q := db.BatchQueue
	switch kind {
	case "approvals":
		q = db.ApprovalQueue
	case "discovery":
		q = db.DiscoveryQueue
	}
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			msg, err := q.Receive(ctx)
			if err != nil || msg == nil {
				continue
			}
			runErr := fn(ctx, string(msg.ID), string(msg.Body))
			if runErr != nil {
				log.Error("queue job failed", "queue", kind, "err", runErr)
				if kind != "discovery" && !errors.Is(runErr, domain.ErrNotFound) && !errors.Is(runErr, domain.ErrConflict) {
					continue
				}
			}
			_ = q.Delete(ctx, msg.ID)
		}
	}
}

func loadInitialLLMSettings(ctx context.Context, cfg *config.Config, repo ports.SettingsRepository, box ports.SecretBox) domain.LLMSettings {
	if enc, err := repo.GetEncrypted(ctx, domain.SettingLLMConfig); err == nil {
		if dec, err := box.Decrypt(enc); err == nil {
			var s domain.LLMSettings
			if err := json.Unmarshal([]byte(dec), &s); err == nil && s.Provider != "" {
				return s
			}
		}
	}
	return domain.LLMSettings{
		Provider: cfg.LLMProvider,
		Model:    cfg.LLMModel,
		APIKey:   cfg.LLMAPIKey,
		BaseURL:  cfg.LLMBaseURL,
	}
}
