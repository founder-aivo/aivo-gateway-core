package middleware

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/aivo/gateway/internal/model"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

// Helper to create a logger-free auth middleware for tests
func noOpLogger() *mockLogger {
	return &mockLogger{}
}

type mockLogger struct{}

func (l *mockLogger) Info(msg string, args ...any)    {}
func (l *mockLogger) Error(msg string, args ...any)    {}
func (l *mockLogger) Warn(msg string, args ...any)    {}
func (l *mockLogger) Debug(msg string, args ...any)   {}
func (l *mockLogger) With(args ...any) *mockLogger     { return l }

func TestAuthMiddleware_RequireAPIKey_Missing(t *testing.T) {
	app := fiber.New()
	am := NewAuthMiddleware(nil)
	app.Use(am.RequireAPIKey())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)

	var body map[string]any
	err = json.NewDecoder(resp.Body).Decode(&body)
	if err != nil {
		t.Fatalf("decode body failed: %v", err)
	}
	assert.Equal(t, model.ErrCodeUnauthorized, body["code"])
}

func TestAuthMiddleware_RequireAPIKey_InvalidFormat(t *testing.T) {
	app := fiber.New()
	am := NewAuthMiddleware(nil)
	app.Use(am.RequireAPIKey())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Aivo-API-Key", "invalid_key_format")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)

	var body map[string]any
	err = json.NewDecoder(resp.Body).Decode(&body)
	if err != nil {
		t.Fatalf("decode body failed: %v", err)
	}
	assert.Equal(t, model.ErrCodeInvalidAPIKey, body["code"])
}

func TestAuthMiddleware_RequireAPIKey_ValidLive(t *testing.T) {
	app := fiber.New()
	am := NewAuthMiddleware(nil)
	app.Use(am.RequireAPIKey())
	app.Get("/test", func(c *fiber.Ctx) error {
		apiKey := c.Locals("api_key").(string)
		return c.SendString("api_key=" + apiKey)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Aivo-API-Key", "pk_aivo_live_abc123xyz")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}

func TestAuthMiddleware_RequireAPIKey_ValidTest(t *testing.T) {
	app := fiber.New()
	am := NewAuthMiddleware(nil)
	app.Use(am.RequireAPIKey())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Aivo-API-Key", "pk_aivo_test_abc123xyz")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}

func TestAuthMiddleware_RequireOrgID_Missing(t *testing.T) {
	app := fiber.New()
	am := NewAuthMiddleware(nil)
	app.Use(am.RequireOrgID())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)

	var body map[string]any
	err = json.NewDecoder(resp.Body).Decode(&body)
	if err != nil {
		t.Fatalf("decode body failed: %v", err)
	}
	assert.Equal(t, model.ErrCodeUnauthorized, body["code"])
}

func TestAuthMiddleware_RequireOrgID_Present(t *testing.T) {
	app := fiber.New()
	am := NewAuthMiddleware(nil)
	app.Use(am.RequireOrgID())
	app.Get("/test", func(c *fiber.Ctx) error {
		orgID := c.Locals("organization_id").(string)
		return c.SendString("org_id=" + orgID)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Aivo-Org-ID", "org_abc123")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}

func TestAuthMiddleware_OptionalAPIKey_Missing(t *testing.T) {
	app := fiber.New()
	am := NewAuthMiddleware(nil)
	app.Use(am.OptionalAPIKey())
	app.Get("/test", func(c *fiber.Ctx) error {
		apiKey, ok := c.Locals("api_key").(string)
		if !ok || apiKey == "" {
			return c.SendString("no_key")
		}
		return c.SendString("key=" + apiKey)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}

func TestAuthMiddleware_OptionalAPIKey_Present(t *testing.T) {
	app := fiber.New()
	am := NewAuthMiddleware(nil)
	app.Use(am.OptionalAPIKey())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Aivo-API-Key", "pk_aivo_test_abc")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}

func TestAuthMiddleware_Combined(t *testing.T) {
	app := fiber.New()
	am := NewAuthMiddleware(nil)
	app.Use(am.RequireAPIKey())
	app.Use(am.RequireOrgID())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("authorized")
	})

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Aivo-API-Key", "pk_aivo_test_abc")
	req.Header.Set("X-Aivo-Org-ID", "org_xyz")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}