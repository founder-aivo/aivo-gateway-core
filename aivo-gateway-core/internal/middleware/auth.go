package middleware

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/aivo/gateway/internal/model"
	"github.com/aivo/gateway/internal/repository"
	"github.com/gofiber/fiber/v2"
)

const (
	APIKeyHeader = "X-Aivo-API-Key"
	OrgIDHeader  = "X-Aivo-Org-ID"
)

// APIKeyAuthenticator validates raw API keys (implemented by repository.APIKeyRepo).
type APIKeyAuthenticator interface {
	Authenticate(ctx context.Context, rawKey string) (*model.AuthenticatedOrg, error)
}

type AuthMiddleware struct {
	keys   APIKeyAuthenticator
	logger *slog.Logger
}

func NewAuthMiddleware(keys APIKeyAuthenticator, logger *slog.Logger) *AuthMiddleware {
	return &AuthMiddleware{keys: keys, logger: logger}
}

func (am *AuthMiddleware) RequireAPIKey() fiber.Handler {
	return func(c *fiber.Ctx) error {
		apiKey := c.Get(APIKeyHeader)
		if apiKey == "" {
			return model.RespondError(c, fiber.StatusUnauthorized,
				model.ErrCodeUnauthorized, "API key required in X-Aivo-API-Key header.")
		}
		if !isValidAPIKeyFormat(apiKey) {
			return model.RespondError(c, fiber.StatusUnauthorized,
				model.ErrCodeInvalidAPIKey, "Invalid API key format.")
		}
		if am.keys == nil {
			return model.RespondError(c, fiber.StatusInternalServerError,
				model.ErrCodeInternal, "API key validation unavailable.")
		}

		org, err := am.keys.Authenticate(c.UserContext(), apiKey)
		if err != nil {
			if errors.Is(err, repository.ErrAPIKeyNotFound) {
				return model.RespondError(c, fiber.StatusUnauthorized,
					model.ErrCodeInvalidAPIKey, "API key is invalid or has been revoked.")
			}
			am.logger.Error("api key authenticate failed", "error", err)
			return model.RespondError(c, fiber.StatusInternalServerError,
				model.ErrCodeInternal, "API key validation failed.")
		}

		headerOrg := c.Get(OrgIDHeader)
		if headerOrg != "" && headerOrg != org.OrganizationID {
			return model.RespondError(c, fiber.StatusForbidden,
				model.ErrCodeUnauthorized, "X-Aivo-Org-ID does not match API key organization.")
		}

		c.Locals("auth_org", org)
		c.Locals("organization_id", org.OrganizationID)
		c.Locals("api_key", apiKey)
		return c.Next()
	}
}

func (am *AuthMiddleware) OptionalAPIKey() fiber.Handler {
	return func(c *fiber.Ctx) error {
		apiKey := c.Get(APIKeyHeader)
		if apiKey == "" {
			return c.Next()
		}
		if !isValidAPIKeyFormat(apiKey) || am.keys == nil {
			return c.Next()
		}
		org, err := am.keys.Authenticate(c.UserContext(), apiKey)
		if err == nil && org != nil {
			c.Locals("auth_org", org)
			c.Locals("organization_id", org.OrganizationID)
			c.Locals("api_key", apiKey)
		}
		return c.Next()
	}
}

func isValidAPIKeyFormat(apiKey string) bool {
	return strings.HasPrefix(apiKey, "pk_aivo_live_") || strings.HasPrefix(apiKey, "pk_aivo_test_")
}

// AuthOrgFromContext returns the authenticated organization attached by RequireAPIKey.
func AuthOrgFromContext(c *fiber.Ctx) *model.AuthenticatedOrg {
	v := c.Locals("auth_org")
	if v == nil {
		return nil
	}
	org, _ := v.(*model.AuthenticatedOrg)
	return org
}
