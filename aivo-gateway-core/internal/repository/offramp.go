package repository

import (
	"context"
	"errors"
	"time"

	"github.com/aivo/gateway/internal/database"
	"github.com/aivo/gateway/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type OfframpRepo struct {
	db *database.DB
}

func NewOfframpRepo(db *database.DB) *OfframpRepo {
	return &OfframpRepo{db: db}
}

func (r *OfframpRepo) Create(ctx context.Context, p *model.OfframpPayout) error {
	if p.ID == "" {
		p.ID = uuid.New().String()
	}
	const q = `
		INSERT INTO offramp_payouts (
			id, organization_id, bank_account_id, aivo_payout_id, xendit_disburse_id,
			source_tx_hash, source_chain, source_token,
			gross_amount_idr, aivo_fee_idr, net_amount_idr, status
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`
	_, err := r.db.Pool.Exec(ctx, q,
		p.ID, p.OrganizationID, p.BankAccountID, p.AivoPayoutID, p.XenditDisburseID,
		p.SourceTxHash, p.SourceChain, p.SourceToken,
		p.GrossAmountIDR, p.AivoFeeIDR, p.NetAmountIDR, p.Status,
	)
	return err
}

func (r *OfframpRepo) GetBySourceTxHash(ctx context.Context, txHash string) (*model.OfframpPayout, error) {
	const q = `
		SELECT id, organization_id, bank_account_id, aivo_payout_id, xendit_disburse_id,
			source_tx_hash, source_chain, source_token,
			gross_amount_idr, aivo_fee_idr, net_amount_idr, status,
			created_at, updated_at, completed_at
		FROM offramp_payouts WHERE source_tx_hash = $1`
	row := r.db.Pool.QueryRow(ctx, q, txHash)
	return scanOfframp(row)
}

func (r *OfframpRepo) MarkDisbursing(ctx context.Context, aivoPayoutID, xenditID string) error {
	const q = `
		UPDATE offramp_payouts SET status = 'DISBURSING', xendit_disburse_id = $2, updated_at = NOW()
		WHERE aivo_payout_id = $1`
	_, err := r.db.Pool.Exec(ctx, q, aivoPayoutID, xenditID)
	return err
}

func (r *OfframpRepo) GetByAivoPayoutID(ctx context.Context, aivoPayoutID string) (*model.OfframpPayout, error) {
	const q = `
		SELECT id, organization_id, bank_account_id, aivo_payout_id, xendit_disburse_id,
			source_tx_hash, source_chain, source_token,
			gross_amount_idr, aivo_fee_idr, net_amount_idr, status,
			created_at, updated_at, completed_at
		FROM offramp_payouts WHERE aivo_payout_id = $1`
	row := r.db.Pool.QueryRow(ctx, q, aivoPayoutID)
	return scanOfframp(row)
}

func (r *OfframpRepo) GetByXenditDisburseID(ctx context.Context, xenditID string) (*model.OfframpPayout, error) {
	const q = `
		SELECT id, organization_id, bank_account_id, aivo_payout_id, xendit_disburse_id,
			source_tx_hash, source_chain, source_token,
			gross_amount_idr, aivo_fee_idr, net_amount_idr, status,
			created_at, updated_at, completed_at
		FROM offramp_payouts WHERE xendit_disburse_id = $1`
	row := r.db.Pool.QueryRow(ctx, q, xenditID)
	return scanOfframp(row)
}

func (r *OfframpRepo) MarkCompleted(ctx context.Context, aivoPayoutID string) error {
	const q = `
		UPDATE offramp_payouts
		SET status = 'COMPLETED', completed_at = NOW(), updated_at = NOW()
		WHERE aivo_payout_id = $1 AND status != 'COMPLETED'`
	_, err := r.db.Pool.Exec(ctx, q, aivoPayoutID)
	return err
}

func (r *OfframpRepo) MarkFailed(ctx context.Context, aivoPayoutID string) error {
	const q = `
		UPDATE offramp_payouts
		SET status = 'FAILED', updated_at = NOW()
		WHERE aivo_payout_id = $1 AND status NOT IN ('COMPLETED', 'FAILED')`
	_, err := r.db.Pool.Exec(ctx, q, aivoPayoutID)
	return err
}

func (r *OfframpRepo) UpdateStatus(ctx context.Context, aivoPayoutID, status string) error {
	const q = `
		UPDATE offramp_payouts SET status = $2, updated_at = NOW()
		WHERE aivo_payout_id = $1`
	_, err := r.db.Pool.Exec(ctx, q, aivoPayoutID, status)
	return err
}

func IsOfframpNotFound(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

// ListStuckDisbursing returns payouts still DISBURSING after updatedBefore (missed webhook recovery).
func (r *OfframpRepo) ListStuckDisbursing(ctx context.Context, updatedBefore time.Time) ([]model.OfframpPayout, error) {
	const q = `
		SELECT id, organization_id, bank_account_id, aivo_payout_id, xendit_disburse_id,
			source_tx_hash, source_chain, source_token,
			gross_amount_idr, aivo_fee_idr, net_amount_idr, status,
			created_at, updated_at, completed_at
		FROM offramp_payouts
		WHERE status = 'DISBURSING' AND updated_at < $1
		ORDER BY updated_at ASC
		LIMIT 100`
	rows, err := r.db.Pool.Query(ctx, q, updatedBefore)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.OfframpPayout
	for rows.Next() {
		p, err := scanOfframp(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

func scanOfframp(row pgx.Row) (*model.OfframpPayout, error) {
	var p model.OfframpPayout
	err := row.Scan(
		&p.ID, &p.OrganizationID, &p.BankAccountID, &p.AivoPayoutID, &p.XenditDisburseID,
		&p.SourceTxHash, &p.SourceChain, &p.SourceToken,
		&p.GrossAmountIDR, &p.AivoFeeIDR, &p.NetAmountIDR, &p.Status,
		&p.CreatedAt, &p.UpdatedAt, &p.CompletedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}
