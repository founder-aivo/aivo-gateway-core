package middleware

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/aivo/gateway/internal/model"
	"github.com/aivo/gateway/internal/repository"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

type stubKeyAuth struct {
	org *model.AuthenticatedOrg
	err error
}

func (s stubKeyAuth) Authenticate(_ context.Context, _ string) (*model.AuthenticatedOrg, error) {
	if s.err != nil {
		return nil, s.err
	}
	if s.org != nil {
		return s.org, nil
	}
	return &model.AuthenticatedOrg{
		OrganizationID: "org_test",
		KYCStatus:      "APPROVED",
		AccountType:    "PERSONAL",
	}, nil
}

func TestAuthMiddleware_RequireAPIKey_Missing(t *testing.T) {
	app := fiber.New()
	am := NewAuthMiddleware(stubKeyAuth{}, nil)
	app.Use(am.RequireAPIKey())
	app.Get("/test", func(c *fiber.Ctx) error { return c.SendString("ok") })

	req := httptest.NewRequest("GET", "/test", nil)
	resp, _ := app.Test(req)
	assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
}

func TestAuthMiddleware_RequireAPIKey_InvalidFormat(t *testing.T) {
	app := fiber.New()
	am := NewAuthMiddleware(stubKeyAuth{}, nil)
	app.Use(am.RequireAPIKey())
	app.Get("/test", func(c *fiber.Ctx) error { return c.SendString("ok") })

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Aivo-API-Key", "invalid_key_format")
	resp, _ := app.Test(req)
	assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)

	var body map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&body)
	assert.Equal(t, model.ErrCodeInvalidAPIKey, body["code"])
}

func TestAuthMiddleware_RequireAPIKey_ValidFromDB(t *testing.T) {
	app := fiber.New()
	am := NewAuthMiddleware(stubKeyAuth{
		org: &model.AuthenticatedOrg{
			OrganizationID: "org_abc",
			KYCStatus:      "APPROVED",
			AccountType:    "PERSONAL",
		},
	}, nil)
	app.Use(am.RequireAPIKey())
	app.Get("/test", func(c *fiber.Ctx) error {
		org := AuthOrgFromContext(c)
		return c.SendString(org.OrganizationID)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Aivo-API-Key", "pk_aivo_test_abc123xyz")
	resp, _ := app.Test(req)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}

func TestAuthMiddleware_RequireAPIKey_Revoked(t *testing.T) {
	app := fiber.New()
	am := NewAuthMiddleware(stubKeyAuth{err: repository.ErrAPIKeyNotFound}, nil)
	app.Use(am.RequireAPIKey())
	app.Get("/test", func(c *fiber.Ctx) error { return c.SendString("ok") })

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Aivo-API-Key", "pk_aivo_live_abc123xyz")
	resp, _ := app.Test(req)
	assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
}

func TestAuthMiddleware_RequireAPIKey_OrgMismatch(t *testing.T) {
	app := fiber.New()
	am := NewAuthMiddleware(stubKeyAuth{
		org: &model.AuthenticatedOrg{OrganizationID: "org_real"},
	}, nil)
	app.Use(am.RequireAPIKey())
	app.Get("/test", func(c *fiber.Ctx) error { return c.SendString("ok") })

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Aivo-API-Key", "pk_aivo_test_abc")
	req.Header.Set("X-Aivo-Org-ID", "org_wrong")
	resp, _ := app.Test(req)
	assert.Equal(t, fiber.StatusForbidden, resp.StatusCode)
}

func TestAuthMiddleware_OptionalAPIKey_Missing(t *testing.T) {
	app := fiber.New()
	am := NewAuthMiddleware(stubKeyAuth{}, nil)
	app.Use(am.OptionalAPIKey())
	app.Get("/test", func(c *fiber.Ctx) error {
		if AuthOrgFromContext(c) != nil {
			return c.SendString("has_org")
		}
		return c.SendString("no_key")
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, _ := app.Test(req)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}
