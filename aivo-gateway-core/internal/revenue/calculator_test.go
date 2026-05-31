package revenue

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestCalculateFee(t *testing.T) {
	tests := []struct {
		name            string
		amountIdr       float64
		isSwapSubdomain bool
		wantAivoFee     string
		wantNetAmt      string
	}{
		{
			name:            "B2C Swap - 100000 IDR, 2% fee",
			amountIdr:       100000.00,
			isSwapSubdomain: true,
			wantAivoFee:     "2000",
			wantNetAmt:      "98000",
		},
		{
			name:            "B2B App - 1500000 IDR, 1% fee",
			amountIdr:       1500000.00,
			isSwapSubdomain: false,
			wantAivoFee:     "15000",
			wantNetAmt:      "1485000",
		},
		{
			name:            "B2C Swap - 100050 IDR, fractional",
			amountIdr:       100050.00,
			isSwapSubdomain: true,
			wantAivoFee:     "2001",
			wantNetAmt:      "98049",
		},
		{
			name:            "B2C Swap - 10000 IDR minimum",
			amountIdr:       10000.00,
			isSwapSubdomain: true,
			wantAivoFee:     "200",
			wantNetAmt:      "9800",
		},
		{
			name:            "B2B App - 5000000 IDR large",
			amountIdr:       5000000.00,
			isSwapSubdomain: false,
			wantAivoFee:     "50000",
			wantNetAmt:      "4950000",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateFee(tt.amountIdr, tt.isSwapSubdomain)
			if !got.AivoRevenueIdr.Equal(decimal.RequireFromString(tt.wantAivoFee)) {
				t.Errorf("AivoRevenueIdr = %v, want %v", got.AivoRevenueIdr, tt.wantAivoFee)
			}
			if !got.NetAmountIdr.Equal(decimal.RequireFromString(tt.wantNetAmt)) {
				t.Errorf("NetAmountIdr = %v, want %v", got.NetAmountIdr, tt.wantNetAmt)
			}
		})
	}
}

func TestResolveFeeTier(t *testing.T) {
	if got := ResolveFeeTier("swap.aivo.sh", "", ""); got != TierNonKYC {
		t.Errorf("swap host tier = %s, want %s", got, TierNonKYC)
	}
	if got := ResolveFeeTier("api.aivo.sh", "APPROVED", "INSTITUTION"); got != TierCorporate {
		t.Errorf("corporate tier = %s, want %s", got, TierCorporate)
	}
}

func TestCalculateDynamicFee(t *testing.T) {
	tests := []struct {
		name        string
		amountIdr   float64
		tier        string
		wantAivoFee string
	}{
		{
			name:        "Personal KYC - 1.5% dari 1 juta",
			amountIdr:   1000000.00,
			tier:        TierPersonal,
			wantAivoFee: "15000",
		},
		{
			name:        "Corporate KYC - 1.0% dari 1 juta",
			amountIdr:   1000000.00,
			tier:        TierCorporate,
			wantAivoFee: "10000",
		},
		{
			name:        "Non-KYC - 2.0% dari 1 juta",
			amountIdr:   1000000.00,
			tier:        TierNonKYC,
			wantAivoFee: "20000",
		},
		{
			name:        "Unknown tier falls back to Non-KYC",
			amountIdr:   1000000.00,
			tier:        "UNKNOWN",
			wantAivoFee: "20000",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateDynamicFee(tt.amountIdr, tt.tier)
			if !got.AivoRevenueIdr.Equal(decimal.RequireFromString(tt.wantAivoFee)) {
				t.Errorf("AivoRevenueIdr = %v, want %v", got.AivoRevenueIdr, tt.wantAivoFee)
			}
		})
	}
}
