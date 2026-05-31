package config

import (
	"testing"
)

func TestValidateB2BQRISAmount(t *testing.T) {
	if err := ValidateB2BQRISAmount(50_000); err != nil {
		t.Fatalf("expected valid amount, got %v", err)
	}
	if err := ValidateB2BQRISAmount(5_000); err == nil {
		t.Fatal("expected error for amount below minimum")
	}
	if err := ValidateB2BQRISAmount(6_000_000); err == nil {
		t.Fatal("expected error for amount above QRIS max")
	}
}

func TestValidatePaymentMethodLimit_B2B(t *testing.T) {
	if err := ValidatePaymentMethodLimit(100_000, "QRIS", "B2B_WIDGET"); err != nil {
		t.Fatalf("valid B2B QRIS amount: %v", err)
	}
	if err := ValidatePaymentMethodLimit(100_000, "QRIS", "B2C_SWAP"); err != nil {
		t.Fatalf("valid swap QRIS amount: %v", err)
	}
}

func TestConfigFields(t *testing.T) {
	cfg := &Config{
		AppEnv:           "test",
		ServerPort:       "8080",
		DatabaseURL:      "postgres://localhost:5432/aivo",
		RedisURL:         "redis://localhost:6379",
		RateLimitMax:     5,
		RateLimitWindowHrs: 1,
		WorkerURL:        "http://127.0.0.1:3001",
	}
	if cfg.RateLimitMax != 5 {
		t.Errorf("RateLimitMax = %d, want 5", cfg.RateLimitMax)
	}
	if cfg.WorkerURL == "" {
		t.Error("WorkerURL should be set")
	}
}
