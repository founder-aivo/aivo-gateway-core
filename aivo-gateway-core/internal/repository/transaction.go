package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/aivo/gateway/internal/database"
	"github.com/aivo/gateway/internal/model"
	"github.com/jackc/pgx/v5"
)

type TransactionRepo struct {
	db *database.DB
}

func NewTransactionRepo(db *database.DB) *TransactionRepo {
	return &TransactionRepo{db: db}
}

func (r *TransactionRepo) Create(ctx context.Context, tx *model.Transaction) error {
	query := `
		INSERT INTO global_topups (
			id, organization_id, aivo_tx_id, xendit_invoice_id, xendit_external_id,
			source_currency, fiat_amount, payment_method, target_chain, target_token,
			destination_wallet, gross_amount_idr, aivo_fee_idr, net_settlement_idr,
			estimated_crypto_payout, status, kyc_status, offramp_account_type
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18
		)`

	_, err := r.db.Pool.Exec(ctx, query,
		tx.ID, tx.OrganizationID, tx.AivoTxID, tx.XenditInvoiceID, tx.XenditExternalID,
		tx.SourceCurrency, tx.FiatAmount, tx.PaymentMethod, tx.TargetChain, tx.TargetToken,
		tx.DestinationWallet, tx.GrossAmountIDR, tx.AivoFeeIDR, tx.NetSettlementIDR,
		tx.EstimatedCryptoPayout, tx.Status, tx.KYCStatus, tx.OfframpAccountType,
	)
	if err != nil {
		return fmt.Errorf("insert transaction: %w", err)
	}
	return nil
}

func (r *TransactionRepo) GetByAivoTxID(ctx context.Context, aivoTxID string) (*model.Transaction, error) {
	query := `
		SELECT id, organization_id, aivo_tx_id, xendit_invoice_id, xendit_external_id,
			source_currency, fiat_amount, payment_method, target_chain, target_token,
			destination_wallet, gross_amount_idr, aivo_fee_idr, net_settlement_idr,
			estimated_crypto_payout, on_chain_tx_hash, status, kyc_status, offramp_account_type,
			created_at, updated_at, paid_at
		FROM global_topups WHERE aivo_tx_id = $1`

	row := r.db.Pool.QueryRow(ctx, query, aivoTxID)
	return r.scanTransaction(row)
}

func (r *TransactionRepo) GetByXenditExternalID(ctx context.Context, externalID string) (*model.Transaction, error) {
	query := `SELECT id, organization_id, aivo_tx_id, xendit_invoice_id, xendit_external_id,
		source_currency, fiat_amount, payment_method, target_chain, target_token,
		destination_wallet, gross_amount_idr, aivo_fee_idr, net_settlement_idr,
		estimated_crypto_payout, on_chain_tx_hash, status, kyc_status, offramp_account_type,
		created_at, updated_at, paid_at
		FROM global_topups WHERE xendit_external_id = $1`

	row := r.db.Pool.QueryRow(ctx, query, externalID)
	return r.scanTransaction(row)
}

func (r *TransactionRepo) UpdateStatus(ctx context.Context, aivoTxID string, status model.TransactionStatus) error {
	query := `UPDATE global_topups SET status = $2, updated_at = NOW() WHERE aivo_tx_id = $1`
	_, err := r.db.Pool.Exec(ctx, query, aivoTxID, status)
	return err
}

func (r *TransactionRepo) MarkPaid(ctx context.Context, aivoTxID string) error {
	query := `UPDATE global_topups SET status = $2, paid_at = NOW(), updated_at = NOW() WHERE aivo_tx_id = $1`
	_, err := r.db.Pool.Exec(ctx, query, aivoTxID, model.StatusPaidAwaitingDispense)
	return err
}

func (r *TransactionRepo) SetOnChainTxHash(ctx context.Context, aivoTxID string, txHash string) error {
	query := `UPDATE global_topups SET on_chain_tx_hash = $2, status = $3, updated_at = NOW() WHERE aivo_tx_id = $1`
	_, err := r.db.Pool.Exec(ctx, query, aivoTxID, txHash, model.StatusSuccessOnChain)
	return err
}

func (r *TransactionRepo) SetXenditInvoiceID(ctx context.Context, aivoTxID string, invoiceID string) error {
	query := `UPDATE global_topups SET xendit_invoice_id = $2 WHERE aivo_tx_id = $1`
	_, err := r.db.Pool.Exec(ctx, query, aivoTxID, invoiceID)
	return err
}

func (r *TransactionRepo) scanTransaction(row pgx.Row) (*model.Transaction, error) {
	var tx model.Transaction
	err := row.Scan(
		&tx.ID, &tx.OrganizationID, &tx.AivoTxID, &tx.XenditInvoiceID, &tx.XenditExternalID,
		&tx.SourceCurrency, &tx.FiatAmount, &tx.PaymentMethod, &tx.TargetChain, &tx.TargetToken,
		&tx.DestinationWallet, &tx.GrossAmountIDR, &tx.AivoFeeIDR, &tx.NetSettlementIDR,
		&tx.EstimatedCryptoPayout, &tx.OnChainTxHash, &tx.Status, &tx.KYCStatus, &tx.OfframpAccountType,
		&tx.CreatedAt, &tx.UpdatedAt, &tx.PaidAt,
	)
	if err != nil {
		return nil, err
	}
	return &tx, nil
}

// Circuit breaker
func (r *TransactionRepo) GetCircuitBreakerStatus(ctx context.Context, chain string) (*model.CircuitBreakerStatus, error) {
	query := `SELECT id, chain, halt_state, updated_at FROM circuit_breakers WHERE chain = $1`
	row := r.db.Pool.QueryRow(ctx, query, chain)
	var cb model.CircuitBreakerStatus
	err := row.Scan(&cb.ID, &cb.Chain, &cb.HaltState, &cb.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &cb, nil
}

func (r *TransactionRepo) UpsertCircuitBreaker(ctx context.Context, chain string, haltState bool) error {
	query := `
		INSERT INTO circuit_breakers (id, chain, halt_state, updated_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (chain) DO UPDATE SET halt_state = $3, updated_at = NOW()`
	_, err := r.db.Pool.Exec(ctx, query, "cb-"+chain, chain, haltState)
	return err
}

// GetStuckPendingTxns returns transactions in PENDING_PAYMENT older than cutoff.
func (r *TransactionRepo) GetStuckPendingTxns(ctx context.Context, cutoff time.Time) ([]model.Transaction, error) {
	const query = `
		SELECT id, organization_id, aivo_tx_id, xendit_invoice_id, xendit_external_id,
			source_currency, fiat_amount, payment_method, target_chain, target_token,
			destination_wallet, gross_amount_idr, aivo_fee_idr, net_settlement_idr,
			estimated_crypto_payout, on_chain_tx_hash, status, kyc_status, offramp_account_type,
			created_at, updated_at, paid_at
		FROM global_topups
		WHERE status = $1 AND created_at < $2
		ORDER BY created_at ASC
		LIMIT 100`
	rows, err := r.db.Pool.Query(ctx, query, model.StatusPendingPayment, cutoff)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txns []model.Transaction
	for rows.Next() {
		var tx model.Transaction
		if err := rows.Scan(
			&tx.ID, &tx.OrganizationID, &tx.AivoTxID, &tx.XenditInvoiceID, &tx.XenditExternalID,
			&tx.SourceCurrency, &tx.FiatAmount, &tx.PaymentMethod, &tx.TargetChain, &tx.TargetToken,
			&tx.DestinationWallet, &tx.GrossAmountIDR, &tx.AivoFeeIDR, &tx.NetSettlementIDR,
			&tx.EstimatedCryptoPayout, &tx.OnChainTxHash, &tx.Status, &tx.KYCStatus, &tx.OfframpAccountType,
			&tx.CreatedAt, &tx.UpdatedAt, &tx.PaidAt,
		); err != nil {
			return nil, err
		}
		txns = append(txns, tx)
	}
	return txns, rows.Err()
}