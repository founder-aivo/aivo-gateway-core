package handler

import (
	"github.com/aivo/gateway/internal/cache"
	"github.com/aivo/gateway/internal/model"
	"github.com/aivo/gateway/internal/repository"
	"github.com/gofiber/fiber/v2"
)

const liveTxStatusPrefix = "live_tx_status:"

type StatusHandler struct {
	repo  *repository.TransactionRepo
	cache *cache.Cache
}

func NewStatusHandler(repo *repository.TransactionRepo, c *cache.Cache) *StatusHandler {
	return &StatusHandler{repo: repo, cache: c}
}

// GetTransactionStatus returns live status from Redis, falling back to Postgres.
// GET /v1/transactions/:aivo_tx_id/status
func (h *StatusHandler) GetTransactionStatus(c *fiber.Ctx) error {
	aivoTxID := c.Params("aivo_tx_id")
	if aivoTxID == "" {
		return model.RespondError(c, fiber.StatusBadRequest,
			model.ErrCodeValidation, "transaction id is required.")
	}

	ctx := c.UserContext()
	live, err := h.cache.Get(ctx, liveTxStatusPrefix+aivoTxID)
	if err == nil && live != "" {
		return c.JSON(fiber.Map{
			"transaction_id": aivoTxID,
			"status":         live,
			"source":         "cache",
		})
	}

	tx, err := h.repo.GetByAivoTxID(ctx, aivoTxID)
	if err != nil {
		return model.RespondError(c, fiber.StatusNotFound,
			model.ErrCodeValidation, "Transaction not found.")
	}

	return c.JSON(fiber.Map{
		"transaction_id": aivoTxID,
		"status":         tx.Status,
		"tx_hash":        derefStr(tx.TxHash),
		"source":         "database",
	})
}

func derefStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
