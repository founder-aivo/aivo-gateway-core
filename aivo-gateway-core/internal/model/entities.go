package model

import "time"

// GlobalTopup maps 1:1 to the global_topups table (Neon Postgres).
type GlobalTopup struct {
	ID                string
	AivoTxID          string
	ExternalID        string
	OrganizationID    *string
	GrossAmountIDR    string
	AivoFeeIDR        string
	NetAmountIDR      string
	RouteType         string
	DestinationWallet string
	Chain             string
	Token             string
	PaymentMethod     string
	XenditInvoiceID   *string
	XenditQRString    *string
	XenditVANumber    *string
	XenditExpiry      *time.Time
	Status            TransactionStatus
	DBOSWorkflowID    *string
	TxHash            *string
	EmittedAmount     *string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	PaidAt            *time.Time
	EmittedAt         *time.Time
}

// Transaction is an alias for GlobalTopup.
type Transaction = GlobalTopup

// DeveloperAPIKey maps to developer_api_keys.
type DeveloperAPIKey struct {
	ID             string
	OrganizationID string
	KeyHash        string
	KeyPrefix      string
	KeyType        string
	Status         string
	CreatedAt      time.Time
	RevokedAt      *time.Time
}

// TransactionStatus matches global_topups.status CHECK constraint.
type TransactionStatus string

const (
	StatusPendingPayment TransactionStatus = "PENDING_PAYMENT"
	StatusPaid           TransactionStatus = "PAID"
	StatusOnChainEmitted TransactionStatus = "ON_CHAIN_EMITTED"
	StatusFailed         TransactionStatus = "FAILED"
	StatusExpired        TransactionStatus = "EXPIRED"
	StatusCancelled      TransactionStatus = "CANCELLED"
)

// CircuitBreakerStatus per-chain halt flag.
type CircuitBreakerStatus struct {
	ID        string
	Chain     string
	HaltState bool
	UpdatedAt time.Time
}
