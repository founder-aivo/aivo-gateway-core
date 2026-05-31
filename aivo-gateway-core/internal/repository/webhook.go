package repository

import (
	"context"
	"errors"

	"github.com/aivo/gateway/internal/database"
	"github.com/jackc/pgx/v5"
)

type WebhookRepo struct {
	db *database.DB
}

func NewWebhookRepo(db *database.DB) *WebhookRepo {
	return &WebhookRepo{db: db}
}

// TryMarkProcessed returns false if this webhook id was already processed (idempotent skip).
func (r *WebhookRepo) TryMarkProcessed(ctx context.Context, webhookID, externalID, status string) (bool, error) {
	const q = `
		INSERT INTO processed_webhooks (id, external_id, event_status)
		VALUES ($1, $2, $3)
		ON CONFLICT (id) DO NOTHING`
	tag, err := r.db.Pool.Exec(ctx, q, webhookID, externalID, status)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (r *WebhookRepo) WasProcessed(ctx context.Context, webhookID string) (bool, error) {
	const q = `SELECT 1 FROM processed_webhooks WHERE id = $1`
	var one int
	err := r.db.Pool.QueryRow(ctx, q, webhookID).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}
