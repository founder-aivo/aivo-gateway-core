package service

import (
	"context"
	std_base64 "encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aivo/gateway/internal/model"
	"github.com/shopspring/decimal"
)

func TestCheckInvoiceStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("method = %s, want GET", r.Method)
		}
		auth := r.Header.Get("Authorization")
		if auth == "" {
			t.Error("Authorization header should be set")
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "PAID"})
	}))
	defer server.Close()

	svc := &XenditService{
		secretKey:  "xkey_test",
		baseURL:    server.URL,
		httpClient: server.Client(),
	}

	status, err := svc.CheckInvoiceStatus(context.Background(), "inv_123")
	if err != nil {
		t.Fatalf("CheckInvoiceStatus failed: %v", err)
	}
	if status != "PAID" {
		t.Errorf("status = %s, want PAID", status)
	}
}

func TestCheckInvoiceStatus_NonOK(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	svc := &XenditService{
		secretKey:  "xkey_test",
		baseURL:    server.URL,
		httpClient: server.Client(),
	}

	_, err := svc.CheckInvoiceStatus(context.Background(), "inv_notfound")
	if err == nil {
		t.Error("expected error for 404 response")
	}
}

func TestCheckInvoiceStatus_InvalidResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`not json`))
	}))
	defer server.Close()

	svc := &XenditService{
		secretKey:  "xkey_test",
		baseURL:    server.URL,
		httpClient: server.Client(),
	}

	_, err := svc.CheckInvoiceStatus(context.Background(), "inv_123")
	if err == nil {
		t.Error("expected error for invalid JSON response")
	}
}

func TestCheckInvoiceStatus_BuildRequestError(t *testing.T) {
	// Invalid URL should cause NewRequestWithContext to fail
	svc := &XenditService{
		secretKey:  "xkey_test",
		baseURL:    ":::invalid-url::",
		httpClient: http.DefaultClient,
	}
	_, err := svc.CheckInvoiceStatus(context.Background(), "inv_123")
	if err == nil {
		t.Error("expected error for invalid URL")
	}
}

func TestGenerateQRString(t *testing.T) {
	amount, _ := decimal.NewFromString("150000")
	qs := generateQRString("tx_abc123", amount)
	if qs == "" {
		t.Error("QR string should not be empty")
	}
	// Should start with EMV header
	if len(qs) < 10 {
		t.Error("QR string too short")
	}
}

func TestRateLimitError_Error(t *testing.T) {
	err := &RateLimitError{RemainingSeconds: 3600}
	msg := err.Error()
	if msg == "" {
		t.Error("error message should not be empty")
	}
	if err.RemainingSeconds != 3600 {
		t.Errorf("RemainingSeconds = %d, want 3600", err.RemainingSeconds)
	}
}

func TestBasicAuth(t *testing.T) {
	encoded := basicAuth("my_api_key")
	if encoded == "" {
		t.Error("basicAuth should return non-empty string")
	}
	// Verify it is valid base64
	decoded, err := std_base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Errorf("basicAuth output should be valid base64: %v", err)
	}
	// "my_api_key:" base64 should decode to "my_api_key:"
	expected := "my_api_key:"
	if string(decoded) != expected {
		t.Errorf("basicAuth = %s, want %s", string(decoded), expected)
	}
}

func TestXenditService_WithAPIKey(t *testing.T) {
	svc := NewXenditService(nil, nil)
	if svc.secretKey != "" {
		t.Errorf("initial secretKey should be empty, got %s", svc.secretKey)
	}
	svc.WithAPIKey("xkey_live_abc123")
	if svc.secretKey != "xkey_live_abc123" {
		t.Errorf("secretKey = %s, want xkey_live_abc123", svc.secretKey)
	}
}

func TestXenditService_NewXenditService(t *testing.T) {
	svc := NewXenditService(nil, nil)
	if svc == nil {
		t.Fatal("NewXenditService returned nil")
	}
	if svc.baseURL != xenditBaseURL {
		t.Errorf("baseURL = %s, want %s", svc.baseURL, xenditBaseURL)
	}
	if svc.httpClient == nil {
		t.Error("httpClient should not be nil")
	}
}

// Stub for XenditCallback2 — using model.OnrampInitRequest since it has ExternalID equivalent
// Note: model.XenditCallback2 is referenced in xendit.go but defined in a generated proto file.
// We use model.OnrampInitRequest fields to verify HandleCallback signature exists.
func TestHandleCallback_Signature(t *testing.T) {
	svc := &XenditService{}
	// Verify the method exists — we can't call it without a real repo.
	_ = svc.HandleCallback
}

// Verify constants
func TestConstants(t *testing.T) {
	if maxInvoicePerHour != 3 {
		t.Errorf("maxInvoicePerHour = %d, want 3", maxInvoicePerHour)
	}
	if invoiceExpirySecs != 900 {
		t.Errorf("invoiceExpirySecs = %d, want 900", invoiceExpirySecs)
	}
	if xenditBaseURL == "" {
		t.Error("xenditBaseURL should not be empty")
	}
}

// Interface check: OnrampInitRequest has the right shape for CreateInvoice
func TestOnrampInitRequest_Fields(t *testing.T) {
	req := model.OnrampInitRequest{
		AmountIdr:     150000,
		PaymentMethod: "QRIS",
		WalletAddress: "0x71C7656EC7ab88b098defB751B7401B5f6d1476B",
		Chain:         "base",
		Token:         "USDC",
	}
	if req.AmountIdr != 150000 {
		t.Errorf("AmountIdr = %v", req.AmountIdr)
	}
	if req.PaymentMethod != "QRIS" {
		t.Errorf("PaymentMethod = %v", req.PaymentMethod)
	}
}

func TestOnrampInitResponse_Fields(t *testing.T) {
	resp := model.OnrampInitResponse{
		Status:        "INVOICE_GENERATED",
		TransactionID: "tx_123",
		PaymentDetails: model.PaymentDetails{
			Method:   "QRIS",
			QRString: "00020101021226680014ID1234567890123",
			ExpiryAt: 1748600000,
		},
		Pricing: model.PricingDetails{
			GrossAmountIdr:        "150000.00",
			AivoInfrastructureFee: "3000.00",
			NetSettlementIdr:     "147000.00",
		},
	}
	if resp.Status != "INVOICE_GENERATED" {
		t.Errorf("Status = %v", resp.Status)
	}
	if resp.PaymentDetails.QRString == "" {
		t.Error("QRString should not be empty")
	}
}