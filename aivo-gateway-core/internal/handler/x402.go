package handler

import (
	"github.com/aivo/gateway/internal/model"
	"github.com/aivo/gateway/internal/repository"
	"github.com/aivo/gateway/internal/web3"
	"github.com/gofiber/fiber/v2"
)

type X402Handler struct {
	repo *repository.TransactionRepo
}

func NewX402Handler(repo *repository.TransactionRepo) *X402Handler {
	return &X402Handler{repo: repo}
}

// PaymentRequired proxies to web3 x402 response builder.
func (h *X402Handler) PaymentRequired(c *fiber.Ctx) error {
	amount := c.QueryFloat("amount_idr", 0)
	if amount <= 0 {
		return model.RespondError(c, fiber.StatusBadRequest,
			model.ErrCodeValidation, "amount_idr query parameter is required.")
	}
	return web3.PaymentRequired(c, amount)
}

// Resolve verifies fiat payment before granting machine access.
// POST /v1/x402/resolve
func (h *X402Handler) Resolve(c *fiber.Ctx) error {
	var body struct {
		PaymentReference string `json:"payment_reference"`
		TransactionID    string `json:"transaction_id"`
	}
	if err := c.BodyParser(&body); err != nil {
		return model.RespondError(c, fiber.StatusBadRequest,
			model.ErrCodeMalformed, "Malformed JSON payload.")
	}
	if body.TransactionID == "" {
		return model.RespondError(c, fiber.StatusBadRequest,
			model.ErrCodeValidation, "transaction_id is required.")
	}

	tx, err := h.repo.GetByAivoTxID(c.UserContext(), body.TransactionID)
	if err != nil {
		return model.RespondError(c, fiber.StatusNotFound,
			model.ErrCodeValidation, "Unknown transaction_id.")
	}

	switch tx.Status {
	case model.StatusPaid, model.StatusOnChainEmitted:
		return c.JSON(fiber.Map{
			"status":          "PAYMENT_RESOLVED",
			"access_granted":  true,
			"transaction_id":  body.TransactionID,
			"ledger_status":   tx.Status,
			"payment_reference": body.PaymentReference,
		})
	default:
		return c.Status(fiber.StatusPaymentRequired).JSON(fiber.Map{
			"status":         "PAYMENT_PENDING",
			"access_granted": false,
			"transaction_id": body.TransactionID,
			"ledger_status":  tx.Status,
			"code":           "AIVO_X402_PAYMENT_REQUIRED",
		})
	}
}
