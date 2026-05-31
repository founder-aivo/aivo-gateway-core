package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestX402Handler_Resolve_MissingTransactionID(t *testing.T) {
	app := fiber.New()
	h := &X402Handler{}
	app.Post("/resolve", h.Resolve)

	body := bytes.NewBufferString(`{"payment_reference":"ref"}`)
	req := httptest.NewRequest(http.MethodPost, "/resolve", body)
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}
