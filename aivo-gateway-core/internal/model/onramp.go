package model

// OnrampInitRequest represents a B2B onramp initiation request.
// POST /v1/onramp/initiate
type OnrampInitRequest struct {
	AmountIdr      float64 `json:"amount_idr"   validate:"required,gt=9999"`
	PaymentMethod  string  `json:"payment_method" validate:"required,oneof=QRIS BCA MANDIRI BRI BNI"`
	WalletAddress  string  `json:"wallet_address" validate:"required,evm_wallet"`
	Chain          string  `json:"chain"         validate:"required,oneof=base solana polygon"`
	Token          string  `json:"token"         validate:"required,oneof=USDC USDT"`
	OrganizationID string  `json:"organization_id,omitempty"`
}

// OnrampInitResponse is the JSON response for a successful invoice generation.
// HTTP 200 OK
type OnrampInitResponse struct {
	Status         string         `json:"status"`
	TransactionID  string         `json:"transaction_id"`
	PaymentDetails PaymentDetails `json:"payment_details"`
	Pricing        PricingDetails `json:"pricing"`
}

// PaymentDetails includes QR string or VA number from Xendit.
type PaymentDetails struct {
	Method     string `json:"method"`
	QRString   string `json:"qr_string,omitempty"`
	InvoiceURL string `json:"invoice_url,omitempty"`
	VANumber   string `json:"va_number,omitempty"`
	Bank       string `json:"bank,omitempty"`
	ExpiryAt   int64  `json:"expiry_at"`
}

// PricingDetails shows the fee breakdown.
type PricingDetails struct {
	GrossAmountIdr        string `json:"gross_amount_idr"`
	AivoInfrastructureFee string `json:"aivo_infrastructure_fee_idr"`
	NetSettlementIdr      string `json:"net_settlement_idr"`
	EstimatedCryptoPayout string `json:"estimated_crypto_payout,omitempty"`
}