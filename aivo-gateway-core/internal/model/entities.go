package model

// NOTE: Organization type is defined in model.go.
// This file provides GlobalTopup (the raw DB row type used by repository)
// and DeveloperAPIKey.  GlobalTopup is aliased to Transaction so that
// repository code can continue to use model.Transaction after the rename.
// The field names in GlobalTopup/Transaction must match what pgx scans from
// the SQL query in repository/transaction.go.
//
// ─── raw DB entity (repository layer) ───────────────────────────────────────

// GlobalTopup maps 1:1 to the global_topups table in Neon Postgres.
// Exposed as model.Transaction for the rest of the application.
type GlobalTopup struct {
	ID                    string `json:"id"`
	AivoTxID              string `json:"aivo_tx_id"`
	ExternalID            string `json:"external_id"`
	OrganizationID        string `json:"organization_id,omitempty"`
	GrossAmountIDR        string `json:"gross_amount_idr"`
	AivoFeeIDR            string `json:"aivo_fee_idr"`
	NetSettlementIDR      string `json:"net_settlement_idr"`
	RouteType             string `json:"route_type"`
	DestinationWallet     string `json:"destination_wallet"`
	Chain                 string `json:"chain"`
	Token                 string `json:"token"`
	PaymentMethod         string `json:"payment_method"`
	XenditInvoiceID       string `json:"xendit_invoice_id,omitempty"`
	XenditQRString        string `json:"xendit_qr_string,omitempty"`
	XenditVANumber        string `json:"xendit_va_number,omitempty"`
	XenditExpiry          string `json:"xendit_expiry,omitempty"`
	XenditExternalID      string `json:"xendit_external_id,omitempty"`
	Status                string `json:"status"`
	DBOSWorkflowID        string `json:"dbos_workflow_id,omitempty"`
	TxHash                string `json:"tx_hash,omitempty"`
	EmittedAmount         string `json:"emitted_amount,omitempty"`
	CreatedAt             string `json:"created_at"`
	UpdatedAt             string `json:"updated_at"`
	PaidAt                string `json:"paid_at,omitempty"`
	EmittedAt             string `json:"emitted_at,omitempty"`
	FiatAmount            string `json:"fiat_amount"`
	SourceCurrency        string `json:"source_currency"`
	TargetChain           string `json:"target_chain"`
	TargetToken           string `json:"target_token"`
	EstimatedCryptoPayout string `json:"estimated_crypto_payout"`
	KYCStatus             string `json:"kyc_status"`
	OfframpAccountType    string `json:"offramp_account_type"`
	OnChainTxHash         string `json:"on_chain_tx_hash"`
}

// Transaction is an alias for GlobalTopup — used throughout the application.
type Transaction = GlobalTopup

// DeveloperAPIKey maps to the developer_api_keys table.
type DeveloperAPIKey struct {
	ID             string `json:"id"`
	OrganizationID string `json:"organization_id"`
	KeyHash        string `json:"-"`
	KeyPrefix      string `json:"key_prefix"`
	KeyType        string `json:"key_type"`
	Status         string `json:"status"`
	CreatedAt      string `json:"created_at"`
	RevokedAt      string `json:"revoked_at,omitempty"`
}

// ─── statuses (used by repository) ─────────────────────────────────────────

// TransactionStatus represents the status of a GlobalTopup/Transaction.
type TransactionStatus string

const (
	StatusPendingPayment      TransactionStatus = "PENDING_PAYMENT"
	StatusPaidAwaitingDispense TransactionStatus = "PAID_AWAITING_DISPENSE"
	StatusSuccessOnChain      TransactionStatus = "SUCCESS_ON_CHAIN"
	StatusFailed             TransactionStatus = "FAILED"
)

// CircuitBreakerStatus represents per-chain circuit breaker state.
type CircuitBreakerStatus struct {
	ID        string `json:"id"`
	Chain     string `json:"chain"`
	HaltState bool   `json:"halt_state"`
	UpdatedAt string `json:"updated_at"`
}
