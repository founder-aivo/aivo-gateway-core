package handler

import (
	"testing"

	"github.com/aivo/gateway/internal/model"
	"github.com/aivo/gateway/internal/validator"
)

func init() {
	validator.InitCustomRules()
}

func TestSwapHandler_validateSwapRequest(t *testing.T) {
	h := &SwapHandler{}
	req := &model.SwapExecuteRequest2{
		FiatAmount:        100000,
		PaymentMethod:     "QRIS",
		DestinationWallet: "0x71C7656EC7ab88b098defB751B7401B5f6d1476B",
		TargetChain:       "base",
		TargetToken:       "USDC",
	}
	if err := h.validateSwapRequest(req); err != nil {
		t.Fatalf("expected valid swap request, got %v", err)
	}
	if req.TargetChain != "base" || req.TargetToken != "USDC" {
		t.Fatalf("normalization failed: %+v", req)
	}
}
