package web3

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
)

func TestPaymentRequired_Returns402(t *testing.T) {
	app := fiber.New()
	app.Get("/pay", func(c *fiber.Ctx) error {
		return PaymentRequired(c, 50000.00)
	})

	req := httptest.NewRequest(http.MethodGet, "/pay", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusPaymentRequired {
		t.Errorf("status = %d, want 402", resp.StatusCode)
	}
	if h := resp.Header.Get("X-Aivo-X402-Version"); h != X402Version {
		t.Errorf("X402-Version = %s, want %s", h, X402Version)
	}
}

func TestResolve_Success(t *testing.T) {
	app := fiber.New()
	app.Post("/resolve", Resolve)

	body := bytes.NewBufferString(`{"payment_reference":"ref_123","transaction_id":"tx_456"}`)
	req := httptest.NewRequest(http.MethodPost, "/resolve", body)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}
	var result map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&result)
	if result["access_granted"] != true {
		t.Errorf("access_granted = %v, want true", result["access_granted"])
	}
}

func TestResolve_MissingTransactionID(t *testing.T) {
	app := fiber.New()
	app.Post("/resolve", Resolve)

	body := bytes.NewBufferString(`{"payment_reference":"ref_123"}`)
	req := httptest.NewRequest(http.MethodPost, "/resolve", body)
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}

func TestNewRPCClient(t *testing.T) {
	client := NewRPCClient("https://validation.cloud")
	if client == nil {
		t.Fatal("NewRPCClient returned nil")
	}
	if client.httpClient.Timeout != 15*time.Second {
		t.Errorf("timeout = %v, want 15s", client.httpClient.Timeout)
	}
}

func TestSimulatedBroadcast(t *testing.T) {
	hash1 := SimulatedBroadcast("base", "0xABC", 100.0)
	hash2 := SimulatedBroadcast("base", "0xABC", 100.0)
	if hash1 != hash2 {
		t.Error("SimulatedBroadcast should be deterministic")
	}
}

func TestRPCClient_Broadcast_InvalidHost(t *testing.T) {
	client := NewRPCClient("https://invalid-host-xyz.test")
	_, err := client.Broadcast(context.Background(), "base", "0xtxdata")
	if err == nil {
		t.Error("Broadcast should error on unreachable host")
	}
}
