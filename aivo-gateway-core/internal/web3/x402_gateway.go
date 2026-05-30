package web3

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// X402PaymentRequiredResponse returns HTTP 402 with x402 v2 headers.
func X402PaymentRequiredResponse(c *fiber.Ctx, requiredAmount float64, currency string) error {
	c.Set("Content-Type", "application/json")
	c.Set("X-Aivo-X402-Version", "2026.2.0")
	c.Set("X-Aivo-Required-Fiat-Amount", strconv.FormatFloat(requiredAmount, 'f', 2, 64))
	c.Set("X-Aivo-Required-Currency", currency)
	c.Set("X-Aivo-Payment-Routing-Target", "https://api.aivo.sh/v1/x402/resolve")

	return c.Status(http.StatusPaymentRequired).JSON(fiber.Map{
		"error":             "Payment Required",
		"code":              "AIVO_X402_PAYMENT_REQUIRED",
		"message":           fmt.Sprintf("Fiat amount %s %s must be paid before access.", strconv.FormatFloat(requiredAmount, 'f', 2, 64), currency),
		"x402_version":      "2026.2.0",
		"required_amount":   requiredAmount,
		"currency":          currency,
		"payment_url":       "https://api.aivo.sh/v1/x402/resolve",
	})
}

// HandleX402Resolve handles the payment resolution callback after fiat payment.
func HandleX402Resolve(c *fiber.Ctx) error {
	var body struct {
		PaymentReference string `json:"payment_reference"`
		TransactionID    string `json:"transaction_id"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Malformed JSON",
			"code":  "AIVO_ERR_MALFORMED_JSON",
		})
	}
	if body.TransactionID == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Missing transaction_id",
			"code":  "AIVO_ERR_MISSING_FIELD",
		})
	}
	return c.JSON(fiber.Map{
		"status":          "PAYMENT_RESOLVED",
		"access_granted":  true,
		"transaction_id":  body.TransactionID,
	})
}
