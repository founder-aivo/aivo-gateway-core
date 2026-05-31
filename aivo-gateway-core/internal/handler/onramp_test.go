package handler

import (
	"testing"

	"github.com/aivo/gateway/internal/model"
	"github.com/aivo/gateway/internal/revenue"
	"github.com/aivo/gateway/internal/validator"
)

func init() {
	validator.InitCustomRules()
}

func TestOnrampHandler_validateOnrampRequest(t *testing.T) {
	h := &OnrampHandler{}

	tests := []struct {
		name    string
		req     *model.OnrampInitRequest
		wantErr bool
	}{
		{
			name: "valid QRIS request",
			req: &model.OnrampInitRequest{
				AmountIdr:     150000,
				PaymentMethod: "QRIS",
				WalletAddress: "0x71C7656EC7ab88b098defB751B7401B5f6d1476B",
				Chain:         "base",
				Token:         "USDC",
			},
			wantErr: false,
		},
		{
			name: "missing amount",
			req: &model.OnrampInitRequest{
				PaymentMethod: "QRIS",
				WalletAddress: "0x71C7656EC7ab88b098defB751B7401B5f6d1476B",
				Chain:         "base",
				Token:         "USDC",
			},
			wantErr: true,
		},
		{
			name: "invalid payment method",
			req: &model.OnrampInitRequest{
				AmountIdr:     150000,
				PaymentMethod: "PAYPAL",
				WalletAddress: "0x71C7656EC7ab88b098defB751B7401B5f6d1476B",
				Chain:         "base",
				Token:         "USDC",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := h.validateOnrampRequest(tt.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateOnrampRequest() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestFeeBreakdownFormatting(t *testing.T) {
	fees := revenue.CalculateDynamicFee(100000, revenue.TierNonKYC)
	if fees.AivoRevenueIdr.StringFixed(2) != "2000.00" {
		t.Errorf("fee = %s, want 2000.00", fees.AivoRevenueIdr.StringFixed(2))
	}
	if fees.NetAmountIdr.StringFixed(2) != "98000.00" {
		t.Errorf("net = %s, want 98000.00", fees.NetAmountIdr.StringFixed(2))
	}
}
