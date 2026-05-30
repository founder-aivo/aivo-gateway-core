package main

import (
	"context"
	"crypto/tls"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aivo/gateway/internal/cache"
	"github.com/aivo/gateway/internal/config"
	"github.com/aivo/gateway/internal/database"
	"github.com/aivo/gateway/internal/handler"
	"github.com/aivo/gateway/internal/middleware"
	"github.com/aivo/gateway/internal/repository"
	"github.com/aivo/gateway/internal/service"
	"github.com/getsentry/sentry-go"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/redis/go-redis/v9"
)

var redisClient *redis.Client

func main() {
	// 1. Load configuration (panics on missing required env vars)
	cfg := config.Load()

	// 2. Initialize structured JSON logger
	config.InitStructuredLogger(cfg.AppEnv)
	slog.Info("aivo gateway starting",
		"env", cfg.AppEnv,
		"port", cfg.ServerPort,
	)

	// 3. Initialize Sentry error monitoring (non-fatal if DSN missing)
	if cfg.SentryDSN != "" {
		if err := sentry.Init(sentry.ClientOptions{
			Dsn:         cfg.SentryDSN,
			Environment: cfg.AppEnv,
		}); err != nil {
			log.Fatalf("Sentry init failed: %v", err)
		}
		defer sentry.Flush(2 * time.Second)
	}

	// 4. Initialize Upstash Redis (anti-spam rate limiting)
	redisOpts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		slog.Error("redis URL parse failed", "error", err)
		os.Exit(1)
	}
	if redisOpts.TLSConfig == nil {
		redisOpts.TLSConfig = &tls.Config{InsecureSkipVerify: false}
	}
	redisClient = redis.NewClient(redisOpts)
	if err := redisClient.Ping(context.Background()).Err(); err != nil {
		slog.Error("upstash redis handshake failed", "error", err)
		os.Exit(1)
	}
	defer redisClient.Close()
	slog.Info("upstash redis connected", "addr", redisOpts.Addr)

	// 5. Build Fiber V2 HTTP gateway
	app := fiber.New(fiber.Config{
		AppName:      "PT AIVO GLOBAL TECHNOLOGY Core Backend API Engine",
		BodyLimit:    2 * 1024 * 1024, // 2MB max payload
		ErrorHandler: globalErrorHandler,
	})

	// 5a. Global middleware
	app.Use(requestid.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*", // restrict in production
		AllowMethods: "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders: "Content-Type,Authorization,X-API-Key,X-Request-ID",
	}))
	// Panic recovery (Sentry-aware)
	app.Use(middleware.NewSentryRecovery())

	// 6. Register routes
	setupRoutes(app, cfg)

	// 7. DBOS durable runtime init (Phase 1 skeleton — full init when db ready)
	// var dbosRuntime *dbos.DBOS // uncommented when DBOS fully wired
	// dbosRuntime, err = dbos.Init(dbos.NewContext())
	// if err != nil {
	//     slog.Error("DBOS runtime init failed", "error", err)
	//     os.Exit(1)
	// }
	// defer dbosRuntime.Destroy()

	// 8. Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		slog.Info("shutdown signal received, stopping server")
		if err := app.ShutdownWithTimeout(10 * time.Second); err != nil {
			slog.Error("graceful shutdown failed", "error", err)
		}
	}()

	// 9. Start server
	addr := ":" + cfg.ServerPort
	slog.Info("server listening", "addr", addr)
	if err := app.Listen(addr); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}

// globalErrorHandler handles unhandled Fiber errors.
func globalErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}
	slog.Error("unhandled fiber error",
		"path", c.Path(),
		"method", c.Method(),
		"error", err.Error(),
		"status", code,
	)
	return c.Status(code).JSON(fiber.Map{
		"error":   "Internal Server Error",
		"code":    "AIVO_ERR_UNHANDLED",
		"message": "An unexpected error occurred",
	})
}

// setupRoutes registers all API routes.
func setupRoutes(app *fiber.App, cfg *config.Config) {
	// Build dependencies using the real constructors
	db, err := database.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		slog.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()
	slog.Info("database connected")

	txRepo := repository.NewTransactionRepo(db)

	redisCache, err := cache.New(context.Background(), cfg.RedisURL)
	if err != nil {
		slog.Error("redis cache init failed", "error", err)
		os.Exit(1)
	}
	defer redisCache.Close()

	xenditSvc := service.NewXenditService(txRepo, redisCache)
	onrampH := handler.NewOnrampHandler(txRepo, xenditSvc, redisCache, slog.Default())
	callbackH := handler.NewCallbackHandler(xenditSvc, cfg.XenditCallbackSecret, slog.Default())
	healthH := handler.NewHealthHandler(db, redisCache)

	// Rate limiter (anti-spam: 3 requests/hour per IP on public invoice endpoint)
	rateLimiter := middleware.NewRateLimiter(redisClient, cfg.RateLimitMax, cfg.RateLimitWindowHrs)

	// Health checks
	app.Get("/health", healthH.Liveness)
	app.Get("/ready", func(c *fiber.Ctx) error {
		if err := redisClient.Ping(c.Context()).Err(); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"status": "not ready",
				"reason": "redis unreachable",
			})
		}
		return c.JSON(fiber.Map{"status": "ready"})
	})

	// v1 API routes
	v1 := app.Group("/v1")

	// Public invoice generation (rate limited: 3/hour per IP)
	v1.Use("/onramp", rateLimiter.FiberMiddleware())
	v1.Post("/onramp/initiate", onrampH.InitiateB2BOnramp)

	// Xendit webhook callback — verified by signature
	v1.Post("/callbacks/xendit", callbackH.HandleXenditCallback)

	// TODO: wire swap.aivo.sh route (Phase 2)
	// TODO: wire gRPC server on :50051 (Phase 4)
	// TODO: wire DBOS workflows (Phase 1 complete)
}
