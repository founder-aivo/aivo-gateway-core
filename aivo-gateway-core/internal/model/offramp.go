package model

import "time"

// BankAccount maps to registered_bank_accounts.
type BankAccount struct {
	ID             string    `json:"id"`
	OrganizationID string    `json:"organization_id"`
	BankCode       string    `json:"bank_code"`
	AccountNumber  string    `json:"account_number"`
	AccountName    string    `json:"account_name"`
	CreatedAt      time.Time `json:"created_at"`
}

// OfframpPayout maps to offramp_payouts.
type OfframpPayout struct {
	ID               string
	OrganizationID   string
	BankAccountID    string
	AivoPayoutID     string
	XenditDisburseID *string
	SourceTxHash     string
	SourceChain      string
	SourceToken      string
	GrossAmountIDR   string
	AivoFeeIDR       string
	NetAmountIDR     string
	Status           string
	CreatedAt        time.Time
	UpdatedAt        time.Time
	CompletedAt      *time.Time
}

// RegisterBankAccountRequest registers an off-ramp destination account.
type RegisterBankAccountRequest struct {
	BankCode      string `json:"bank_code"`
	AccountNumber string `json:"account_number"`
	AccountName   string `json:"account_name"`
}

// OfframpInitiateRequest starts crypto-to-fiat off-ramp.
type OfframpInitiateRequest struct {
	BankAccountID string  `json:"bank_account_id"`
	AmountIdr     float64 `json:"amount_idr"`
	SourceChain   string  `json:"source_chain"`
	SourceToken   string  `json:"source_token"`
	TxHash        string  `json:"tx_hash"`
}

// OfframpInitiateResponse returned after Xendit disbursement is submitted.
type OfframpInitiateResponse struct {
	Status           string `json:"status"`
	AivoPayoutID     string `json:"aivo_payout_id"`
	XenditDisburseID string `json:"xendit_disburse_id,omitempty"`
	NetAmountIdr     string `json:"net_amount_idr"`
	SourceTxHash     string `json:"source_tx_hash"`
}
