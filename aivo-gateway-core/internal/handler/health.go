package handler

import (
	"log/slog"
	"time"

	"github.com/aivo/gateway/internal/cache"
	"github.com/aivo/gateway/internal/database"
	"github.com/gofiber/fiber/v2"
)

type HealthHandler struct {
	db    *database.DB
	cache *cache.Cache
}

func NewHealthHandler(db *database.DB, cache *cache.Cache) *HealthHandler {
	return &HealthHandler{db: db, cache: cache}
}

func (h *HealthHandler) Liveness(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":    "alive",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

func (h *HealthHandler) Readiness(c *fiber.Ctx) error {
	ctx := c.UserContext()

	dbOK := true
	if h.db != nil {
		if err := h.db.Pool.Ping(ctx); err != nil {
			dbOK = false
		}
	}

	redisOK := true
	if h.cache != nil {
		redisOK = h.cache.Client.Ping(ctx).Err() == nil
	}

	status := "operational"
	dbStatus := "connected"
	cacheStatus := "connected"
	if !dbOK {
		status = "degraded"
		dbStatus = "disconnected"
	}
	if !redisOK {
		status = "degraded"
		cacheStatus = "disconnected"
	}

	if !dbOK || !redisOK {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"status":     status,
			"db_status":  dbStatus,
			"cache_tier": cacheStatus,
			"runtime":    "DBOS Durable Execution",
			"timestamp":  time.Now().Format(time.RFC3339),
		})
	}

	return c.JSON(fiber.Map{
		"status":     status,
		"db_status":  dbStatus,
		"cache_tier": cacheStatus,
		"runtime":    "DBOS Durable Execution",
		"timestamp":  time.Now().Format(time.RFC3339),
	})
}

func (h *HealthHandler) Livez(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusOK)
}

func (h *HealthHandler) Readyz(c *fiber.Ctx) error {
	ctx := c.UserContext()
	if h.db != nil {
		if err := h.db.Pool.Ping(ctx); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"status": "not ready",
				"reason": "database ping failed",
			})
		}
	}
	return c.SendStatus(fiber.StatusOK)
}

func logRequest(logger *slog.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		logger.Info("request processed",
			"method", c.Method(),
			"path", c.Path(),
			"status", c.Response().StatusCode(),
			"latency_ms", time.Since(start).Milliseconds(),
			"ip", c.IP(),
		)
		return err
	}
}