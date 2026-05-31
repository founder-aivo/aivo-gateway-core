package model

// SwapExecuteRequest for B2C swap (swap.aivo.sh).
// POST /api/v1/swap/execute
type SwapExecuteRequest2 struct {
	FiatAmount        float64 `json:"fiat_amount"         validate:"required,gt=9999"`
	PaymentMethod     string  `json:"payment_method"      validate:"required,oneof=QRIS BCA MANDIRI BRI BNI"`
	DestinationWallet string  `json:"destination_wallet"  validate:"required"`
	TargetChain       string  `json:"target_chain"        validate:"required,oneof=base solana polygon"`
	TargetToken       string  `json:"target_token"        validate:"required,oneof=USDC USDT"`
}

// SwapExecuteResponse is the response for swap execution.
type SwapExecuteResponse2 struct {
	Status         string             `json:"status"`
	SwapID         string             `json:"swap_id"`
	PaymentDetails SwapPaymentDetails `json:"payment_details"`
	Pricing        SwapPricing        `json:"pricing"`
}

// SwapPaymentDetails for consumer-facing payment display.
type SwapPaymentDetails struct {
	Method   string `json:"method"`
	QRString string `json:"qr_string,omitempty"`
	Bank     string `json:"bank,omitempty"`
	VANumber string `json:"va_number,omitempty"`
	ExpiryAt int64  `json:"expiry_at"`
}

// SwapPricing shows fee breakdown for swap.
type SwapPricing struct {
	GrossAmountIdr        string `json:"gross_amount_idr"`
	AivoInfrastructureFeeIdr string `json:"aivo_infrastructure_fee_idr"`
	NetSettlementIdr      string `json:"net_settlement_idr"`
	EstimatedCrypto       string `json:"estimated_crypto_payout"`
}

// XenditCallback is the payload from Xendit webhook.
// POST /v1/callbacks/xendit
type XenditCallback2 struct {
	ID             string  `json:"id"`
	ExternalID     string  `json:"external_id"`
	Amount         float64 `json:"amount"`
	Status         string  `json:"status"`
	PaymentMethod  string  `json:"payment_method"`
	CreatedAt      string  `json:"created_at"`
	PaidAt         string  `json:"paid_at,omitempty"`
	Event          string  `json:"event,omitempty"`
	DisbursementID string  `json:"disbursement_id,omitempty"`
}

// XenditCallbackResponse to 200-OK acknowledge Xendit callbacks.
type XenditCallbackResponse struct {
	Received          bool   `json:"received"`
	Event             string `json:"event"`
	DurableWorkflowID string `json:"durable_workflow_id"`
}

// ErrorResponse is the uniform API error format (HTTP 400/422/429/503).
type ErrorResponse2 struct {
	Error   string            `json:"error"`
	Code    string            `json:"code"`
	Message string            `json:"message,omitempty"`
	Details []ValidationError `json:"details,omitempty"`
}

// ValidationError maps to validator field errors.
type ValidationError struct {
	Field          string `json:"field"`
	Tag            string `json:"tag"`
	RejectedValue  string `json:"rejected_value,omitempty"`
}