package model

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

// ---------------------------------------------------------------------------
// Custom decimal type with JSON round-trip compatibility for API contracts
// ---------------------------------------------------------------------------

// DecimalAmount wraps shopspring/decimal.Decimal so it can unmarshal both
// numeric JSON (e.g. 1500000.00) and string JSON (e.g. "1500000.00") safely.
// This eliminates float64 precision loss on financial fields.
//
// API IN  → float64 in JSON  → unmarshal OK
// API OUT → string in JSON  → marshal   OK
type DecimalAmount struct {
	decimal.Decimal
}

func (d *DecimalAmount) UnmarshalJSON(data []byte) error {
	// Try string first — preserves exact decimal representation from API contract
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		if s == "" {
			d.Decimal = decimal.Zero
			return nil
		}
		dec, err := decimal.NewFromString(s)
		if err != nil {
			return fmt.Errorf("invalid decimal string %q: %w", s, err)
		}
		d.Decimal = dec
		return nil
	}

	// Fall back to numeric: JSON numbers are float64 (loses precision above 2^53),
	// but we compensate by always rounding to 2 decimal places (Sen/IDR precision).
	// This makes "100000" parse identically to "100000.00".
	var f float64
	if err := json.Unmarshal(data, &f); err != nil {
		return fmt.Errorf("DecimalAmount: unable to unmarshal %q as string or number: %w", string(data), err)
	}
	// Round to 2 decimal places to match financial API contract precision
	d.Decimal = decimal.NewFromFloat(f).Round(2)
	return nil
}

func (d DecimalAmount) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.Decimal.StringFixed(2))
}

func ParseDecimal(s string) (DecimalAmount, error) {
	d, err := decimal.NewFromString(s)
	if err != nil {
		return DecimalAmount{}, fmt.Errorf("ParseDecimal: %w", err)
	}
	return DecimalAmount{Decimal: d}, nil
}

// ---------------------------------------------------------------------------
// Organization / developer tenant
// ---------------------------------------------------------------------------

type Organization struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Tier        string    `json:"tier"`
	KYCStatus   string    `json:"kyc_status"`
	AccountType string    `json:"account_type"`
	APIKeyHash  string    `json:"api_key_hash,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ---------------------------------------------------------------------------
// Transaction alias (defined in entities.go to avoid import cycle)
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// Onramp initiation request (B2B developer widget → api.aivo.sh)
// Contract: POST /v1/onramp/initiate
// ---------------------------------------------------------------------------

type OnrampRequest struct {
	OrganizationID string          `json:"organization_id,omitempty"`
	AmountIDR      DecimalAmount   `json:"amount_idr"`          // decimal.Decimal, NOT float64
	PaymentMethod  string          `json:"payment_method" validate:"required"`
	WalletAddress  string          `json:"wallet_address" validate:"required"`
	Chain          string          `json:"chain" validate:"required"`
	Token          string          `json:"token" validate:"required"`
}

// ---------------------------------------------------------------------------
// Onramp / swap invoice response
// Contract: API returns all monetary fields as STRING per spec
// ---------------------------------------------------------------------------

type OnrampResponse struct {
	Status         string          `json:"status"`
	TransactionID string          `json:"transaction_id"`
	PaymentDetails *PaymentDetail  `json:"payment_details"`
	Pricing        *PricingDetail  `json:"pricing"`
}

type PaymentDetail struct {
	Method     string `json:"method"`
	QRString   string `json:"qr_string,omitempty"`
	InvoiceURL string `json:"invoice_url,omitempty"`
	VANumber   string `json:"va_number,omitempty"`
	BankCode   string `json:"bank_code,omitempty"`
	ExpiryAt   int64  `json:"expiry_at"`
}

type PricingDetail struct {
	GrossAmountIDR           string `json:"gross_amount_idr"`
	AivoInfrastructureFeeIDR string `json:"aivo_infrastructure_fee_idr"`
	NetSettlementIDR         string `json:"net_settlement_idr"`
	EstimatedCryptoPayout    string `json:"estimated_crypto_payout"`
}

// ---------------------------------------------------------------------------
// Xendit webhook payload
// ---------------------------------------------------------------------------

type XenditCallback struct {
	ID            string    `json:"id"`
	ExternalID    string    `json:"external_id"`
	Amount        DecimalAmount `json:"amount"` // decimal.Decimal, NOT float64
	Status        string    `json:"status"`
	PaymentMethod string    `json:"payment_method"`
	CreatedAt     time.Time `json:"created_at"`
	PaidAt        time.Time `json:"paid_at"`
}

// ---------------------------------------------------------------------------
// Error response contract
// ---------------------------------------------------------------------------

type ErrorDetail struct {
	Field         string `json:"field,omitempty"`
	Tag           string `json:"tag,omitempty"`
	RejectedValue string `json:"rejected_value,omitempty"`
}

type ErrorResponse struct {
	Error             string        `json:"error"`
	Code              string        `json:"code"`
	Message           string        `json:"message,omitempty"`
	Details           []ErrorDetail `json:"details,omitempty"`
	RetryAfterSeconds int64         `json:"retry_after_seconds,omitempty"`
}

// ---------------------------------------------------------------------------
// Swap execution request (B2C public → swap.aivo.sh)
// Contract: POST /swap/api/v1/swap/execute
// ---------------------------------------------------------------------------

type SwapExecuteRequest struct {
	FiatAmount        DecimalAmount `json:"fiat_amount"`     // decimal.Decimal, NOT float64
	PaymentMethod     string        `json:"payment_method" validate:"required"`
	DestinationWallet string        `json:"destination_wallet" validate:"required"`
	TargetChain       string        `json:"target_chain" validate:"required"`
	TargetToken       string        `json:"target_token" validate:"required"`
}

// ---------------------------------------------------------------------------
// Swap execution response
// ---------------------------------------------------------------------------

type SwapExecuteResponse struct {
	Status         string              `json:"status"`
	SwapID         string              `json:"swap_id"`
	PaymentDetails *SwapPaymentDetail  `json:"payment_details"`
	Pricing        *PricingDetail      `json:"pricing"`
}

type SwapPaymentDetail struct {
	Method   string `json:"method"`
	Bank     string `json:"bank,omitempty"`
	VANumber string `json:"va_number,omitempty"`
	ExpiryAt int64  `json:"expiry_at"`
}

// ---------------------------------------------------------------------------
// Health check response
// ---------------------------------------------------------------------------

type HealthResponse struct {
	Status   string `json:"status"`
	DBState  string `json:"db_state"`
	CacheTier string `json:"cache_tier"`
	DBOSState string `json:"dbos_state"`
	UptimeMs  int64  `json:"uptime_ms"`
}
