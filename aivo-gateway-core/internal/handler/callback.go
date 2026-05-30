package handler

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"

	"github.com/aivo/gateway/internal/model"
	"github.com/aivo/gateway/internal/service"
	"github.com/gofiber/fiber/v2"
)

type CallbackHandler struct {
	xendit *service.XenditService
	repo   interface{}
	logger *slog.Logger
	secret string
}

func NewCallbackHandler(xendit *service.XenditService, webhookSecret string, logger *slog.Logger) *CallbackHandler {
	return &CallbackHandler{
		xendit: xendit,
		secret: webhookSecret,
		logger: logger,
	}
}

func (h *CallbackHandler) HandleXenditCallback(c *fiber.Ctx) error {
	body := c.Body()
	if h.secret != "" && !h.verifySignature(body, c.Get("x-callback-token"), c.Get("x-callback-signature")) {
		h.logger.Warn("xendit callback: invalid signature")
		return model.RespondError(c, fiber.StatusUnauthorized,
			model.ErrCodeUnauthorized, "Invalid webhook signature.")
	}

	var cb model.XenditCallback2
	if err := c.BodyParser(&cb); err != nil {
		return model.RespondError(c, fiber.StatusBadRequest,
			model.ErrCodeValidation, "Malformed callback JSON payload.")
	}

	h.logger.Info("xendit callback received",
		"external_id", cb.ExternalID,
		"status", cb.Status,
		"amount", cb.Amount,
	)

	result, err := h.xendit.HandleCallback(c.UserContext(), &cb)
	if err != nil {
		h.logger.Error("callback processing failed",
			"external_id", cb.ExternalID,
			"err", err,
		)
		return model.RespondError(c, fiber.StatusInternalServerError,
			model.ErrCodeInternal, "Callback processing failed.")
	}

	return c.JSON(result)
}

func (h *CallbackHandler) verifySignature(body []byte, token, signature string) bool {
	if token == h.secret {
		return true
	}
	if signature != "" {
		mac := hmac.New(sha256.New, []byte(h.secret))
		mac.Write(body)
		expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))
		return hmac.Equal([]byte(expected), []byte(signature))
	}
	return false
}

