package middleware

import (
	"encoding/json"
	"fmt"

	"github.com/aivo/gateway/internal/config"
	"github.com/aivo/gateway/internal/model"
	"github.com/gofiber/fiber/v2"
)

// amountProbe reads common JSON amount fields without binding full handler DTOs.
type amountProbe struct {
	AmountIdr     float64 `json:"amount_idr"`
	FiatAmount    float64 `json:"fiat_amount"`
	PaymentMethod string  `json:"payment_method"`
}

// AmountGuard enforces Xendit channel bounds before handlers run.
// route: "B2C_SWAP" | "B2B_WIDGET"
func AmountGuard(route string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var probe amountProbe
		if err := json.Unmarshal(c.Body(), &probe); err != nil {
			return model.RespondError(c, fiber.StatusBadRequest,
				model.ErrCodeMalformed, "Malformed JSON in request body.")
		}

		amount := probe.AmountIdr
		if amount == 0 {
			amount = probe.FiatAmount
		}
		if amount <= 0 {
			return model.RespondError(c, fiber.StatusUnprocessableEntity,
				model.ErrCodeValidation, "Amount must be greater than zero.")
		}
		if probe.PaymentMethod == "" {
			return model.RespondError(c, fiber.StatusUnprocessableEntity,
				model.ErrCodeValidation, "payment_method is required.")
		}

		if err := config.ValidatePaymentMethodLimit(amount, probe.PaymentMethod, route); err != nil {
			var lim *config.TransactionLimitError
			if ok := errorsAsLimit(err, &lim); ok {
				return model.RespondError(c, fiber.StatusUnprocessableEntity,
					model.ErrCodeAmountTooHigh,
					fmt.Sprintf("Amount must be between Rp %.0f and Rp %.0f for %s.",
						lim.Min, lim.Max, probe.PaymentMethod))
			}
			return model.RespondError(c, fiber.StatusBadRequest, model.ErrCodeValidation, err.Error())
		}

		c.Locals("validated_amount", amount)
		c.Locals("validated_payment_method", probe.PaymentMethod)
		return c.Next()
	}
}

func errorsAsLimit(err error, target **config.TransactionLimitError) bool {
	if lim, ok := err.(*config.TransactionLimitError); ok {
		*target = lim
		return true
	}
	return false
}
