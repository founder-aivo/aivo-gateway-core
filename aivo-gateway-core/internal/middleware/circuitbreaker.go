package middleware

import (
	"log/slog"

	"github.com/aivo/gateway/internal/model"
	"github.com/aivo/gateway/internal/repository"
	"github.com/gofiber/fiber/v2"
)

type CircuitBreakerMiddleware struct {
	repo  *repository.TransactionRepo
	logger *slog.Logger
}

func NewCircuitBreaker(repo *repository.TransactionRepo, logger *slog.Logger) *CircuitBreakerMiddleware {
	return &CircuitBreakerMiddleware{repo: repo, logger: logger}
}

func (cbm *CircuitBreakerMiddleware) Check(chain string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		cb, err := cbm.repo.GetCircuitBreakerStatus(c.UserContext(), chain)
		if err != nil {
			cbm.logger.Warn("circuit breaker db lookup failed, allowing request",
				"chain", chain, "err", err)
			return c.Next()
		}
		if cb.HaltState {
			cbm.logger.Warn("circuit breaker active, blocking request",
				"chain", chain)
			return model.RespondError(c, fiber.StatusServiceUnavailable,
				model.ErrCodeCircuitBreaker,
				"The target chain is temporarily halted due to a security incident.")
		}
		return c.Next()
	}
}

func (cbm *CircuitBreakerMiddleware) CheckAll() fiber.Handler {
	return func(c *fiber.Ctx) error {
		chain := c.Params("chain", "")
		if chain == "" {
			return c.Next()
		}
		c.Params("chain")
		return cbm.Check(chain)(c)
	}
}