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

	// 2. Structured JSON logger
	config.InitStructuredLogger(cfg.AppEnv)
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
	xenditSvc := service.NewXenditService(txRepo, redisCache)
	xenditSvc.WithAPIKey(cfg.XenditAPIKey)

	// 7. DBOS Runtime — initialize durable workflow runtime
	dbosCtx := initDBOS(ctx, cfg)
	if dbosCtx != nil {
		defer dbosCtx.Destroy()
		workflow.RegisterWorkflows(dbosCtx)
		slog.Info("DBOS runtime initialized")
	} else {
		slog.Warn("DBOS runtime unavailable — running in fallback mode")
	}

	// 8. Cron reconciliation job — runs every 10 minutes
	reconJob := cron.NewReconciliationJob(10*time.Minute, db, txRepo, xenditSvc)
	go reconJob.Run(ctx)
	slog.Info("cron reconciliation job started", "interval", "10m")

	// 9. Health HTTP server (lightweight — for k8s probes / monitoring)
	app := fiber.New(fiber.Config{
		AppName: "AIVO Worker",
	})
	app.Use(recover.New())
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "operational", "component": "worker"})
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

// initDBOS initializes the DBOS durable workflow runtime backed by the Neon Postgres pool.
func initDBOS(ctx context.Context, cfg *config.Config) *dbos.D BOSContext {
	dbosCtx, err := dbos.NewContext(ctx)
	if err != nil {
		slog.Warn("DBOS context creation failed", "error", err)
		return nil
	}
	return dbosCtx
}
