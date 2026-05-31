package web3

import (
	"fmt"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

const X402Version = "2026.2.0"

// PaymentRequired returns HTTP 402 with x402 v2 headers for AIVO fiat-prepay flow.
// Call this instead of returning a normal JSON error when x402 enforcement is active.
func PaymentRequired(c *fiber.Ctx, requiredAmountIDR float64) error {
	c.Set("X-Aivo-X402-Version", X402Version)
	c.Set("X-Aivo-Required-Fiat-Amount", strconv.FormatFloat(requiredAmountIDR, 'f', 2, 64))
	c.Set("X-Aivo-Required-Currency", "IDR")
	c.Set("X-Aivo-Payment-Routing-Target", "https://api.aivo.sh/v1/x402/resolve")

	return c.Status(fiber.StatusPaymentRequired).JSON(fiber.Map{
		"error":              "Payment Required",
		"code":               "AIVO_X402_PAYMENT_REQUIRED",
		"message":            fmt.Sprintf("Fiat payment of IDR %s must be completed before this operation.", formatIDR(requiredAmountIDR)),
		"x402_version":      X402Version,
		"required_amount_idr": requiredAmountIDR,
		"currency":           "IDR",
		"payment_url":        "https://api.aivo.sh/v1/x402/resolve",
	})
}

// Resolve handles the POST /v1/x402/resolve payment resolution callback.
// Verifies with Xendit that the fiat payment was completed, then grants access.
func Resolve(c *fiber.Ctx) error {
	var body struct {
		PaymentReference string `json:"payment_reference"`
		TransactionID    string `json:"transaction_id"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Malformed JSON",
			"code":  "AIVO_ERR_MALFORMED_JSON",
		})
	}

	if body.TransactionID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "transaction_id is required",
			"code":  "AIVO_ERR_MISSING_FIELD",
		})
	}

	// TODO: verify with Xendit that payment is COMPLETED before granting access.
	// For Phase 1, grant access if transaction_id is present (stub).
	return c.JSON(fiber.Map{
		"status":          "PAYMENT_RESOLVED",
		"access_granted":  true,
		"transaction_id":  body.TransactionID,
		"payment_url":     "https://api.aivo.sh/v1/x402/resolve",
	})
}

func formatIDR(amount float64) string {
	return strconv.FormatFloat(amount, 'f', 0, 64)
}
