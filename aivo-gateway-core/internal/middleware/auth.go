package middleware

import (
	"log/slog"
	"strings"

	"github.com/aivo/gateway/internal/model"
	"github.com/gofiber/fiber/v2"
)

const (
	APIKeyHeader = "X-Aivo-API-Key"
	OrgIDHeader  = "X-Aivo-Org-ID"
)

type AuthMiddleware struct {
	logger *slog.Logger
}

func NewAuthMiddleware(logger *slog.Logger) *AuthMiddleware {
	return &AuthMiddleware{logger: logger}
}

func (am *AuthMiddleware) RequireAPIKey() fiber.Handler {
	return func(c *fiber.Ctx) error {
		apiKey := c.Get(APIKeyHeader)
		if apiKey == "" {
			return model.RespondError(c, fiber.StatusUnauthorized,
				model.ErrCodeUnauthorized, "API key required in X-Aivo-API-Key header.")
		}
		if !strings.HasPrefix(apiKey, "pk_aivo_live_") && !strings.HasPrefix(apiKey, "pk_aivo_test_") {
			return model.RespondError(c, fiber.StatusUnauthorized,
				model.ErrCodeInvalidAPIKey, "Invalid API key format.")
		}
		c.Locals("api_key", apiKey)
		return c.Next()
	}
}

func (am *AuthMiddleware) RequireOrgID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		orgID := c.Get(OrgIDHeader)
		if orgID == "" {
			return model.RespondError(c, fiber.StatusUnauthorized,
				model.ErrCodeUnauthorized, "Organization ID required in X-Aivo-Org-ID header.")
		}
		c.Locals("organization_id", orgID)
		return c.Next()
	}
}

func (am *AuthMiddleware) OptionalAPIKey() fiber.Handler {
	return func(c *fiber.Ctx) error {
		apiKey := c.Get(APIKeyHeader)
		if apiKey != "" {
			c.Locals("api_key", apiKey)
		}
		return c.Next()
	}
}