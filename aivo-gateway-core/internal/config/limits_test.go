package config

import (
	"strings"
	"testing"
)

func TestValidateSwapAmount(t *testing.T) {
	tests := []struct {
		name    string
		amount  float64
		wantErr bool
	}{
		{"Min valid", 10000, false},
		{"Valid mid", 250000, false},
		{"Max valid", 2000000, false},
		{"Below min", 9999, true},
		{"Above max", 2000001, true},
		{"Way below", 0, true},
		{"Way above", 10000000, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSwapAmount(tt.amount)
			hasErr := err != nil
			if hasErr != tt.wantErr {
				t.Errorf("amount=%.0f: got err=%v, want err=%v", tt.amount, hasErr, tt.wantErr)
			}
		})
	}
}

func TestValidateB2BVAAmount(t *testing.T) {
	tests := []struct {
		name   string
		amount float64
		wantOk bool
	}{
		{"Min VA", 10000, true},
		{"Max VA", 5000000000, true},
		{"Above VA max", 5000000001, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateB2BVAAmount(tt.amount)
			hasErr := err != nil
			if hasErr == tt.wantOk {
				t.Errorf("amount=%.0f: invert — got err=%v, want ok=%v", tt.amount, hasErr, tt.wantOk)
			}
		})
	}
}

func TestTransactionLimitError(t *testing.T) {
	err := &TransactionLimitError{Field: "fiat_amount", Min: 10000, Max: 2000000, Received: 5000}
	if !strings.Contains(err.Error(), "out of bounds") {
		t.Errorf("Error() = %q, want 'out of bounds'", err.Error())
	}
}