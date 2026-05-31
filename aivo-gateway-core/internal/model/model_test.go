package model

import (
	"encoding/json"
	"testing"

	"github.com/shopspring/decimal"
)

func TestOnrampRequestJSON(t *testing.T) {
	payload := `{
		"amount_idr": 100000,
		"payment_method": "QRIS",
		"wallet_address": "0xABC123def4560000000000000000000000000000",
		"chain": "base",
		"token": "USDC",
		"organization_id": "org_abc123"
	}`
	var req OnrampRequest
	if err := json.Unmarshal([]byte(payload), &req); err != nil {
		t.Fatalf("failed to unmarshal OnrampRequest: %v", err)
	}
	if req.AmountIDR.Decimal.Cmp(decimal.RequireFromString("100000")) != 0 || req.PaymentMethod != "QRIS" {
		t.Errorf("unexpected field values: %+v", req)
	}

	out, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("failed to marshal OnrampRequest: %v", err)
	}
	var req2 OnrampRequest
	if err := json.Unmarshal(out, &req2); err != nil {
		t.Fatalf("round-trip marshal/unmarshal failed: %v", err)
	}
	if req2.AmountIDR.Decimal.Cmp(req.AmountIDR.Decimal) != 0 {
		t.Errorf("round-trip mismatch: got %+v, want %+v", req2, req)
	}
}

func TestOnrampResponseJSON(t *testing.T) {
	payload := `{
		"status": "INVOICE_GENERATED",
		"transaction_id": "txn_xyz789",
		"payment_details": {
			"method": "QRIS",
			"qr_string": "00020101021226680014ID1234567890123",
			"expiry_at": 1716000000
		},
		"pricing": {
			"gross_amount_idr": "100000.00",
			"aivo_infrastructure_fee_idr": "1000.00",
			"net_settlement_idr": "99000.00",
			"estimated_crypto_payout": "6.19"
		}
	}`
	var resp OnrampResponse
	if err := json.Unmarshal([]byte(payload), &resp); err != nil {
		t.Fatalf("failed to unmarshal OnrampResponse: %v", err)
	}
	if resp.TransactionID != "txn_xyz789" || resp.PaymentDetails.QRString == "" {
		t.Errorf("unexpected field values: %+v", resp)
	}
}

func TestOnrampResponseRoundTrip(t *testing.T) {
	resp := OnrampResponse{
		Status:        "INVOICE_GENERATED",
		TransactionID: "txn_xyz789",
		PaymentDetails: &PaymentDetail{
			Method:   "QRIS",
			QRString: "00020101021226680014ID1234567890123",
			ExpiryAt: 1716000000,
		},
		Pricing: &PricingDetail{
			GrossAmountIDR:           "100000.00",
			AivoInfrastructureFeeIDR: "1000.00",
			NetSettlementIDR:         "99000.00",
			EstimatedCryptoPayout:    "6.19",
		},
	}
	out, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("failed to marshal OnrampResponse: %v", err)
	}
	var resp2 OnrampResponse
	if err := json.Unmarshal(out, &resp2); err != nil {
		t.Fatalf("round-trip marshal/unmarshal failed: %v", err)
	}
	if resp2.TransactionID != resp.TransactionID || resp2.PaymentDetails.Method != "QRIS" {
		t.Errorf("round-trip mismatch: got %+v", resp2)
	}
}

func TestSwapExecuteRequestJSON(t *testing.T) {
	payload := `{
		"fiat_amount": 50000,
		"payment_method": "BCA",
		"destination_wallet": "0xDef456abc7890000000000000000000000000000",
		"target_chain": "polygon",
		"target_token": "USDT"
	}`
	var req SwapExecuteRequest
	if err := json.Unmarshal([]byte(payload), &req); err != nil {
		t.Fatalf("failed to unmarshal SwapExecuteRequest: %v", err)
	}
	if req.FiatAmount.Decimal.Cmp(decimal.RequireFromString("50000")) != 0 || req.TargetChain != "polygon" {
		t.Errorf("unexpected field values: %+v", req)
	}
}

func TestSwapExecuteResponseJSON(t *testing.T) {
	payload := `{
		"status": "INVOICE_GENERATED",
		"swap_id": "swap_abc123",
		"payment_details": {
			"method": "VIRTUAL_ACCOUNT",
			"bank": "BCA",
			"va_number": "1234567890",
			"expiry_at": 1717000000
		},
		"pricing": {
			"gross_amount_idr": "50000.00",
			"aivo_infrastructure_fee_idr": "1000.00",
			"net_settlement_idr": "49000.00",
			"estimated_crypto_payout": "3.06"
		}
	}`
	var resp SwapExecuteResponse
	if err := json.Unmarshal([]byte(payload), &resp); err != nil {
		t.Fatalf("failed to unmarshal SwapExecuteResponse: %v", err)
	}
	if resp.SwapID != "swap_abc123" || resp.PaymentDetails.VANumber != "1234567890" {
		t.Errorf("unexpected field values: %+v", resp)
	}
}

func TestXenditCallbackJSON(t *testing.T) {
	payload := `{
		"id": "evt_12345",
		"external_id": "txn_xyz789",
		"amount": 100000,
		"status": "PAID",
		"payment_method": "EWALLET",
		"created_at": "2025-01-01T10:00:00Z",
		"paid_at": "2025-01-01T10:05:00Z"
	}`
	var cb XenditCallback
	if err := json.Unmarshal([]byte(payload), &cb); err != nil {
		t.Fatalf("failed to unmarshal XenditCallback: %v", err)
	}
	if cb.ID != "evt_12345" || cb.Amount.StringFixed(2) != "100000.00" || cb.Status != "PAID" {
		t.Errorf("unexpected field values: %+v", cb)
	}
}

func TestErrorResponseJSON(t *testing.T) {
	payload := `{
		"error": "Validation Failed",
		"code": "AIVO_ERR_STRUCT_VALIDATION",
		"message": "Invalid request parameters",
		"details": [
			{"field": "amount_idr", "tag": "gt", "rejected_value": "100"}
		]
	}`
	var errResp ErrorResponse
	if err := json.Unmarshal([]byte(payload), &errResp); err != nil {
		t.Fatalf("failed to unmarshal ErrorResponse: %v", err)
	}
	if errResp.Code != "AIVO_ERR_STRUCT_VALIDATION" || len(errResp.Details) != 1 {
		t.Errorf("unexpected field values: %+v", errResp)
	}
}

func TestDecimalAmountUnmarshalBothForms(t *testing.T) {
	// String form
	var d1 DecimalAmount
	if err := json.Unmarshal([]byte(`"150000.00"`), &d1); err != nil {
		t.Fatalf("string unmarshal failed: %v", err)
	}
	if d1.StringFixed(2) != "150000.00" {
		t.Errorf("string form: got %s, want 150000.00", d1.StringFixed(2))
	}

	// Numeric form
	var d2 DecimalAmount
	if err := json.Unmarshal([]byte(`150000.00`), &d2); err != nil {
		t.Fatalf("numeric unmarshal failed: %v", err)
	}
	if d2.StringFixed(2) != "150000.00" {
		t.Errorf("numeric form: got %s, want 150000.00", d2.StringFixed(2))
	}
}

func TestOrganizationStruct(t *testing.T) {
	org := Organization{
		ID:          "org_abc123",
		Name:        "Gemini Web3 Studio",
		AccountType: "personal",
		KYCStatus:   "none",
	}
	if org.ID != "org_abc123" || org.AccountType != "personal" {
		t.Errorf("unexpected org values: %+v", org)
	}
}

func TestTransactionStruct(t *testing.T) {
	tx := Transaction{
		ID:               "tx_aivo_123",
		RouteType:        "offramp",
		GrossAmountIDR:   "100000.00",
		AivoFeeIDR:       "2000.00",
		NetAmountIDR:     "98000.00",
		Status:           "PENDING_PAYMENT",
	}
	if tx.AivoFeeIDR != "2000.00" || tx.Status != "PENDING_PAYMENT" {
		t.Errorf("unexpected tx values: %+v", tx)
	}
}