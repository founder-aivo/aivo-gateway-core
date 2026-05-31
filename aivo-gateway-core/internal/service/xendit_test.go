package service

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestXenditService_CheckRateLimit(t *testing.T) {
	t.Skip("requires Redis integration test")
}

func TestXenditService_basicAuth(t *testing.T) {
	tests := []struct {
		key  string
		want string
	}{
		{
			key:  "test-key",
			want: "dGVzdC1rZXk6",
		},
		{
			key:  "xendit_secret_12345",
			want: "eGVuZGl0X3NlY3JldF8xMjM0NTo=",
		},
		{
			key:  "",
			want: "Og==",
		},
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			got := basicAuth(tt.key)
			if got != tt.want {
				t.Errorf("basicAuth(%q) = %q, want %q", tt.key, got, tt.want)
			}
		})
	}
}

func TestXenditService_generateQRString(t *testing.T) {
	tests := []struct {
		name     string
		txID     string
		amount   float64
		contains string
	}{
		{
			name:     "QRIS string contains transaction ID",
			txID:     "tx_aivo_b2b_1717201234567",
			amount:   150000,
			contains: "tx_aivo_b2b_1717201234567",
		},
		{
			name:     "QRIS string starts with 00020101021226680014ID",
			txID:     "tx_aivo_b2b_1717201234567",
			amount:   150000,
			contains: "00020101021226680014ID",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			amount := decimal.NewFromFloat(tt.amount)
			got := generateQRString(tt.txID, amount)
			if len(got) < 20 {
				t.Errorf("generateQRString() returned too short: %d chars", len(got))
			}
			if !contains(got, tt.contains) {
				t.Errorf("generateQRString() does not contain %q", tt.contains)
			}
		})
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestRateLimitError_Error(t *testing.T) {
	e := &RateLimitError{RemainingSeconds: 3600}
	got := e.Error()
	want := "rate limit exceeded, retry after 3600 seconds"
	if got != want {
		t.Errorf("RateLimitError.Error() = %q, want %q", got, want)
	}
}

func TestRateLimitError_Error_zero(t *testing.T) {
	e := &RateLimitError{RemainingSeconds: 0}
	got := e.Error()
	want := "rate limit exceeded, retry after 0 seconds"
	if got != want {
		t.Errorf("RateLimitError.Error() = %q, want %q", got, want)
	}
}
