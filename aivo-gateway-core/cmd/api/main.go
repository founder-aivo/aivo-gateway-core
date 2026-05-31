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

	"net"
	"net/http"

	"github.com/aivo/gateway/internal/cache"
	"github.com/aivo/gateway/internal/config"
	"github.com/aivo/gateway/internal/database"
	grpchandler "github.com/aivo/gateway/internal/grpc"
	"github.com/aivo/gateway/internal/handler"
	"github.com/aivo/gateway/internal/middleware"
	"github.com/aivo/gateway/internal/repository"
	"github.com/aivo/gateway/internal/service"
	"github.com/aivo/gateway/internal/validator"
	"github.com/aivo/gateway/internal/web3"
	gatewayv1 "github.com/aivo/gateway/proto/gateway/v1"
	"github.com/getsentry/sentry-go"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
)

var redisClient *redis.Client

func main() {
	cfg := config.Load()
	config.InitStructuredLogger(cfg.AppEnv)
	validator.InitCustomRules()

	slog.Info("aivo gateway starting",
		"env", cfg.AppEnv,
		"port", cfg.ServerPort,
	)

	if cfg.SentryDSN != "" {
		if err := sentry.Init(sentry.ClientOptions{
			Dsn:         cfg.SentryDSN,
			Environment: cfg.AppEnv,
		}); err != nil {
			log.Fatalf("Sentry init failed: %v", err)
		}
		defer sentry.Flush(2 * time.Second)
	}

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

	app := fiber.New(fiber.Config{
		AppName:      "PT AIVO GLOBAL TECHNOLOGY Core Backend API Engine",
		BodyLimit:    2 * 1024 * 1024,
		ErrorHandler: globalErrorHandler,
	})

	app.Use(requestid.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.CORSAllowOrigins,
		AllowMethods: "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders: "Content-Type,Authorization,X-API-Key,X-Aivo-API-Key,X-Aivo-Org-ID,X-Request-ID",
	}))
	app.Use(middleware.NewSentryRecovery())

	grpcServer := setupRoutes(app, cfg)
	if grpcServer != nil {
		defer grpcServer.GracefulStop()
	}

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		slog.Info("shutdown signal received, stopping server")
		if err := app.ShutdownWithTimeout(10 * time.Second); err != nil {
			slog.Error("graceful shutdown failed", "error", err)
		}
	}()

	addr := ":" + cfg.ServerPort
	slog.Info("server listening", "addr", addr)
	if err := app.Listen(addr); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}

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

func setupRoutes(app *fiber.App, cfg *config.Config) *grpc.Server {
	ctx := context.Background()
	db, err := database.New(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()
	slog.Info("database connected")

	if err := database.RunMigrations(ctx, db, "db/migrations"); err != nil {
		slog.Error("migrations failed", "error", err)
		os.Exit(1)
	}

	txRepo := repository.NewTransactionRepo(db)

	redisCache, err := cache.New(context.Background(), cfg.RedisURL)
	if err != nil {
		slog.Error("redis cache init failed", "error", err)
		os.Exit(1)
	}
	defer redisCache.Close()

	apiKeyRepo := repository.NewAPIKeyRepo(db)

	xenditSvc := service.NewXenditService(txRepo, redisCache, slog.Default())
	xenditSvc.WithAPIKey(cfg.XenditAPIKey)
	xenditSvc.WithWorkerURL(cfg.WorkerURL)
	xenditSvc.WithAivoWallet(cfg.AivoOperationalWallet)

	bankRepo := repository.NewBankAccountRepo(db)
	offrampRepo := repository.NewOfframpRepo(db)
	xenditSvc.WithOfframpRepo(offrampRepo)
	webhookRepo := repository.NewWebhookRepo(db)
	statsRepo := repository.NewStatsRepo(db)
	orgRepo := repository.NewOrganizationRepo(db)

	onrampH := handler.NewOnrampHandler(txRepo, xenditSvc, redisCache, slog.Default(), cfg.XenditInvoiceExpiryMin)
	swapH := handler.NewSwapHandler(xenditSvc, txRepo, slog.Default(), cfg.XenditInvoiceExpiryMin)
	offrampVerifier := web3.NewOfframpTxVerifier(
		cfg.AivoOperationalWallet,
		cfg.RPCBaseURL,
		cfg.SolanaRPCURL(),
		cfg.OfframpSkipTxVerify,
		cfg.OfframpIdrPerUSDC,
	)
	offrampH := handler.NewOfframpHandler(bankRepo, offrampRepo, xenditSvc, offrampVerifier, slog.Default())
	callbackH := handler.NewCallbackHandler(xenditSvc, webhookRepo, cfg.XenditCallbackSecret, slog.Default())
	statusH := handler.NewStatusHandler(txRepo, redisCache)
	x402H := handler.NewX402Handler(txRepo)
	healthH := handler.NewHealthHandler(db, redisCache)
	authMW := middleware.NewAuthMiddleware(apiKeyRepo, slog.Default())
	circuitBreaker := middleware.NewCircuitBreaker(txRepo, slog.Default())
	rateLimiter := middleware.NewRateLimiter(redisClient, cfg.RateLimitMax, cfg.RateLimitWindowHrs)

	app.Get("/health", healthH.Liveness)
	app.Get("/ready", healthH.Readiness)

	v1 := app.Group("/v1")
	v1.Post("/onramp/initiate",
		authMW.RequireAPIKey(),
		middleware.AmountGuard("B2B_WIDGET"),
		rateLimiter.FiberMiddleware(),
		circuitBreaker.CheckAll(),
		onrampH.InitiateB2BOnramp,
	)
	v1.Post("/swap/execute",
		middleware.AmountGuard("B2C_SWAP"),
		rateLimiter.FiberMiddleware(),
		swapH.ExecuteSwap,
	)
	v1.Post("/offramp/accounts",
		authMW.RequireAPIKey(),
		middleware.OfframpTierGuard(bankRepo),
		offrampH.RegisterBankAccount,
	)
	v1.Get("/offramp/accounts", authMW.RequireAPIKey(), offrampH.ListBankAccounts)
	v1.Post("/offramp/initiate", authMW.RequireAPIKey(), offrampH.InitiateOfframp)
	v1.Get("/offramp/payouts/:aivo_payout_id/status", authMW.RequireAPIKey(), offrampH.GetPayoutStatus)
	v1.Get("/transactions/:aivo_tx_id/status", authMW.OptionalAPIKey(), statusH.GetTransactionStatus)
	v1.Post("/x402/resolve", x402H.Resolve)
	v1.Get("/x402/payment-required", x402H.PaymentRequired)
	v1.Post("/callbacks/xendit", callbackH.HandleXenditCallback)

	return startGRPC(cfg, statsRepo, orgRepo, txRepo, xenditSvc)
}

func startGRPC(
	cfg *config.Config,
	stats *repository.StatsRepo,
	org *repository.OrganizationRepo,
	tx *repository.TransactionRepo,
	xendit *service.XenditService,
) *grpc.Server {
	lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		slog.Warn("gRPC listen failed", "error", err)
		return nil
	}
	gs := grpc.NewServer()
	impl := grpchandler.NewServer(stats, org, tx, xendit, cfg.InvestorAuthToken, slog.Default())
	gatewayv1.RegisterAivoInternalServiceServer(gs, impl)
	go func() {
		slog.Info("gRPC listening", "addr", ":"+cfg.GRPCPort)
		if err := gs.Serve(lis); err != nil && err != http.ErrServerClosed {
			slog.Error("gRPC server failed", "error", err)
		}
	}()
	return gs
}
