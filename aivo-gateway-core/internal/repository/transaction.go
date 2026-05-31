package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/aivo/gateway/internal/database"
	"github.com/aivo/gateway/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type TransactionRepo struct {
	db *database.DB
}

func NewTransactionRepo(db *database.DB) *TransactionRepo {
	return &TransactionRepo{db: db}
}

func (r *TransactionRepo) Create(ctx context.Context, tx *model.Transaction) error {
	if tx.ID == "" {
		tx.ID = uuid.New().String()
	}
	query := `
		INSERT INTO global_topups (
			id, aivo_tx_id, external_id, organization_id,
			gross_amount_idr, aivo_fee_idr, net_amount_idr,
			route_type, destination_wallet, chain, token, payment_method,
			xendit_invoice_id, xendit_qr_string, xendit_va_number, xendit_expiry,
			status, dbos_workflow_id
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18
		)`
	_, err := r.db.Pool.Exec(ctx, query,
		tx.ID, tx.AivoTxID, tx.ExternalID, tx.OrganizationID,
		tx.GrossAmountIDR, tx.AivoFeeIDR, tx.NetAmountIDR,
		tx.RouteType, tx.DestinationWallet, tx.Chain, tx.Token, tx.PaymentMethod,
		tx.XenditInvoiceID, tx.XenditQRString, tx.XenditVANumber, tx.XenditExpiry,
		tx.Status, tx.DBOSWorkflowID,
	)
	if err != nil {
		return fmt.Errorf("insert transaction: %w", err)
	}
	return nil
}

func (r *TransactionRepo) GetByAivoTxID(ctx context.Context, aivoTxID string) (*model.Transaction, error) {
	query := baseSelectQuery() + ` WHERE aivo_tx_id = $1`
	row := r.db.Pool.QueryRow(ctx, query, aivoTxID)
	return scanTopup(row)
}

func (r *TransactionRepo) GetByExternalID(ctx context.Context, externalID string) (*model.Transaction, error) {
	query := baseSelectQuery() + ` WHERE external_id = $1`
	row := r.db.Pool.QueryRow(ctx, query, externalID)
	return scanTopup(row)
}

// GetByXenditExternalID is an alias for GetByExternalID (Xendit external_id = our external_id).
func (r *TransactionRepo) GetByXenditExternalID(ctx context.Context, externalID string) (*model.Transaction, error) {
	return r.GetByExternalID(ctx, externalID)
}

func (r *TransactionRepo) UpdateStatus(ctx context.Context, aivoTxID string, status model.TransactionStatus) error {
	query := `UPDATE global_topups SET status = $2, updated_at = NOW() WHERE aivo_tx_id = $1`
	_, err := r.db.Pool.Exec(ctx, query, aivoTxID, status)
	return err
}

func (r *TransactionRepo) MarkPaid(ctx context.Context, aivoTxID string) error {
	query := `UPDATE global_topups SET status = $2, paid_at = NOW(), updated_at = NOW() WHERE aivo_tx_id = $1`
	_, err := r.db.Pool.Exec(ctx, query, aivoTxID, model.StatusPaid)
	return err
}

func (r *TransactionRepo) SetOnChainEmitted(ctx context.Context, aivoTxID, txHash string) error {
	query := `UPDATE global_topups SET tx_hash = $2, status = $3, emitted_at = NOW(), updated_at = NOW() WHERE aivo_tx_id = $1`
	_, err := r.db.Pool.Exec(ctx, query, aivoTxID, txHash, model.StatusOnChainEmitted)
	return err
}

func (r *TransactionRepo) SetDBOSWorkflowID(ctx context.Context, aivoTxID, workflowID string) error {
	query := `UPDATE global_topups SET dbos_workflow_id = $2, updated_at = NOW() WHERE aivo_tx_id = $1`
	_, err := r.db.Pool.Exec(ctx, query, aivoTxID, workflowID)
	return err
}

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
		ON CONFLICT (chain) DO UPDATE SET halt_state = EXCLUDED.halt_state, updated_at = NOW()`
	_, err := r.db.Pool.Exec(ctx, query, "cb-"+chain, chain, haltState)
	return err
}

func (r *TransactionRepo) GetStuckPendingTxns(ctx context.Context, cutoff time.Time) ([]model.Transaction, error) {
	query := baseSelectQuery() + `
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
		tx, err := scanTopupRow(rows)
		if err != nil {
			return nil, err
		}
		txns = append(txns, *tx)
	}
	return txns, rows.Err()
}

func baseSelectQuery() string {
	return `
		SELECT id, aivo_tx_id, external_id, organization_id,
			gross_amount_idr, aivo_fee_idr, net_amount_idr,
			route_type, destination_wallet, chain, token, payment_method,
			xendit_invoice_id, xendit_qr_string, xendit_va_number, xendit_expiry,
			status, dbos_workflow_id, tx_hash, emitted_amount,
			created_at, updated_at, paid_at, emitted_at
		FROM global_topups`
}

func scanTopup(row pgx.Row) (*model.Transaction, error) {
	return scanTopupRow(row)
}

func scanTopupRow(row pgx.Row) (*model.Transaction, error) {
	var tx model.Transaction
	err := row.Scan(
		&tx.ID, &tx.AivoTxID, &tx.ExternalID, &tx.OrganizationID,
		&tx.GrossAmountIDR, &tx.AivoFeeIDR, &tx.NetAmountIDR,
		&tx.RouteType, &tx.DestinationWallet, &tx.Chain, &tx.Token, &tx.PaymentMethod,
		&tx.XenditInvoiceID, &tx.XenditQRString, &tx.XenditVANumber, &tx.XenditExpiry,
		&tx.Status, &tx.DBOSWorkflowID, &tx.TxHash, &tx.EmittedAmount,
		&tx.CreatedAt, &tx.UpdatedAt, &tx.PaidAt, &tx.EmittedAt,
	)
	if err != nil {
		return nil, err
	}
	return &tx, nil
}
