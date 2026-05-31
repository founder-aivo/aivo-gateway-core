package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aivo/gateway/internal/cache"
	"github.com/aivo/gateway/internal/config"
	"github.com/aivo/gateway/internal/cron"
	"github.com/aivo/gateway/internal/database"
	"github.com/aivo/gateway/internal/repository"
	"github.com/aivo/gateway/internal/service"
	"github.com/aivo/gateway/internal/validator"
	"github.com/aivo/gateway/internal/workflow"
	"github.com/dbos-inc/dbos-transact-golang/dbos"
	"github.com/getsentry/sentry-go"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 1. Load configuration (panics on missing required env vars)
	cfg := config.Load()
	config.InitStructuredLogger(cfg.AppEnv)
	validator.InitCustomRules()
	slog.Info("aivo worker starting", "env", cfg.AppEnv)

	// 3. Sentry error monitoring (non-fatal if DSN missing)
	if cfg.SentryDSN != "" {
		if err := sentry.Init(sentry.ClientOptions{
			Dsn:         cfg.SentryDSN,
			Environment: cfg.AppEnv,
		}); err != nil {
			log.Fatalf("sentry init failed: %v", err)
		}
		defer sentry.Flush(2 * time.Second)
	}

	// 4. Database
	db, err := database.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database init failed: %v", err)
	}
	defer db.Close()
	slog.Info("database connected")

	// 5. Redis
	redisCache, err := cache.New(ctx, cfg.RedisURL)
	if err != nil {
		log.Fatalf("redis init failed: %v", err)
	}
	defer redisCache.Close()

	// 6. Services
	txRepo := repository.NewTransactionRepo(db)
	xenditSvc := service.NewXenditService(txRepo, redisCache, slog.Default())
	xenditSvc.WithAPIKey(cfg.XenditAPIKey)
	xenditSvc.WithWorkerURL(cfg.WorkerURL)
	xenditSvc.WithAivoWallet(cfg.AivoOperationalWallet)
	offrampRepo := repository.NewOfframpRepo(db)
	xenditSvc.WithOfframpRepo(offrampRepo)

	workflow.SetRuntime(db, redisCache, cfg.SolanaRPCURL())
	if cfg.SolanaRPCURL() != "" {
		slog.Info("solana rpc configured for disbursement broadcast")
	} else {
		slog.Warn("no solana rpc url — disbursement uses simulated broadcast")
	}

	// 7. DBOS Runtime — must register ALL workflows BEFORE Launch()
	dbosCtx, dbosQueue := initDBOS(ctx, cfg)
	if dbosCtx != nil {
		defer dbosCtx.Shutdown(10 * time.Second)
		slog.Info("DBOS runtime initialized")
	} else {
		slog.Warn("DBOS runtime unavailable — running in fallback mode")
	}

	// 8. Cron reconciliation job — runs every 10 minutes
	reconJob := cron.NewReconciliationJob(10*time.Minute, db, txRepo, offrampRepo, xenditSvc)
	go reconJob.Run(ctx)
	slog.Info("cron reconciliation job started", "interval", "10m")

	// 9. HTTP handlers wired to DBOS workflows
	app := fiber.New(fiber.Config{
		AppName: "AIVO Worker",
	})
	app.Use(recover.New())
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "operational", "component": "worker"})
	})

	// POST /v1/disbursement — enqueue a disbursement workflow
	app.Post("/v1/disbursement", func(c *fiber.Ctx) error {
		var params workflow.DisbursementParams
		if err := c.BodyParser(&params); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "malformed request body",
				"code":  "AIVO_ERR_MALFORMED_JSON",
			})
		}
		handle, err := workflow.EnqueueDisbursement(dbosCtx, dbosQueue, params)
		if err != nil {
			slog.Error("failed to enqueue disbursement", "error", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "failed to enqueue workflow",
				"code":  "AIVO_ERR_WORKFLOW_ENQUEUE",
			})
		}
		return c.JSON(fiber.Map{
			"status":       "ENQUEUED",
			"workflow_id":  handle.GetWorkflowID(),
			"tx_id":        params.TxID,
		})
	})

	// GET /v1/disbursement/:workflow_id — poll workflow status
	app.Get("/v1/disbursement/:workflow_id", func(c *fiber.Ctx) error {
		wfID := c.Params("workflow_id")
		if dbosCtx == nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"error": "DBOS runtime unavailable",
				"code":  "AIVO_ERR_DBOSS_UNAVAILABLE",
			})
		}
		handle, err := dbosCtx.RetrieveWorkflow(dbosCtx, wfID)
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "workflow not found",
				"code":  "AIVO_ERR_NOT_FOUND",
			})
		}
		status, _ := handle.GetStatus()
		return c.JSON(fiber.Map{
			"workflow_id": wfID,
			"status":     status.Status,
		})
	})

	// 10. Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		slog.Info("worker shutdown signal received")
		cancel()
		_ = app.Shutdown()
	}()

	port := os.Getenv("WORKER_PORT")
	if port == "" {
		port = "3001"
	}
	slog.Info("worker health server listening", "port", port)
	if err := app.Listen(":" + port); err != nil {
		slog.Error("worker server failed", "error", err)
	}
}

// initDBOS initializes the DBOS durable workflow runtime.
// Returns (dbosCtx, workflowQueue). The queue is nil when DBOS is unavailable.
// Conductor (dbos.cloud) is OPTIONAL — DBOS runs fully self-hosted with Postgres only.
func initDBOS(ctx context.Context, cfg *config.Config) (dbos.DBOSContext, dbos.WorkflowQueue) {
	systemDBURL := os.Getenv("DBOS_SYSTEM_DATABASE_URL")
	if systemDBURL == "" {
		slog.Warn("DBOS_SYSTEM_DATABASE_URL not set — DBOS runtime disabled, running in fallback mode")
		return nil, dbos.WorkflowQueue{}
	}

	dbosCtx, err := dbos.NewDBOSContext(ctx, dbos.Config{
		AppName:     "aivo-worker",
		DatabaseURL: systemDBURL,
		Logger:      slog.Default(),
		AdminServer: true,
		AdminServerPort: 3001,
	})
	if err != nil {
		slog.Warn("DBOS context creation failed", "error", err)
		return nil, dbos.WorkflowQueue{}
	}

	// Register ALL workflows BEFORE Launch()
	dbos.RegisterWorkflow(dbosCtx, workflow.ExecuteDisbursement)
	dbos.RegisterWorkflow(dbosCtx, workflow.DisbursementQueueWorkflow)

	// Create disbursement queue with concurrency control
	disbursementQueue := dbos.NewWorkflowQueue(dbosCtx, "disbursement_queue",
		dbos.WithWorkerConcurrency(5),
	)

	// Launch must be called after all registrations — this starts the DBOS runtime
	if err := dbos.Launch(dbosCtx); err != nil {
		slog.Warn("DBOS launch failed", "error", err)
		return nil, dbos.WorkflowQueue{}
	}

	return dbosCtx, disbursementQueue
}
