package model

import (
	"net/http"

	"github.com/gofiber/fiber/v2"
)

const (
	ErrCodeValidation       = "AIVO_ERR_VALIDATION_FAILED"
	ErrCodeUnauthorized     = "AIVO_ERR_UNAUTHORIZED_KEY"
	ErrCodeInvalidAPIKey    = "AIVO_ERR_INVALID_API_KEY"
	ErrCodeRateLimit        = "AIVO_ERR_RATE_LIMIT_EXCEEDED"
	ErrCodeCircuitBreaker   = "AIVO_ERR_CIRCUIT_BREAKER"
	ErrCodeAmountTooHigh    = "AIVO_ERR_AMOUNT_TOO_HIGH"
	ErrCodeInternal         = "AIVO_ERR_INTERNAL"
	ErrCodeMalformed        = "AIVO_ERR_MALFORMED_JSON"
	ErrCodeOnChainVerify    = "AIVO_ERR_ONCHAIN_VERIFY_FAILED"
)

type ApiErrorResponse struct {
	Error   string      `json:"error"`
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

type RateLimitResponse struct {
	Error   string `json:"error"`
	Code    string `json:"code"`
	Message string `json:"message"`
	RetryAfter int `json:"retry_after,omitempty"`
}

func RespondError(c *fiber.Ctx, status int, code, message string) error {
	return c.Status(status).JSON(ApiErrorResponse{
		Error:   http.StatusText(status),
		Code:    code,
		Message: message,
	})
}

func RespondRateLimit(c *fiber.Ctx, message string, retrySeconds int) error {
	return c.Status(fiber.StatusTooManyRequests).JSON(RateLimitResponse{
		Error:        http.StatusText(http.StatusTooManyRequests),
		Code:         ErrCodeRateLimit,
		Message:      message,
		RetryAfter: retrySeconds,
	})
}