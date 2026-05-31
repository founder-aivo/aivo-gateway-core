package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/aivo/gateway/internal/auth"
	"github.com/aivo/gateway/internal/database"
	"github.com/aivo/gateway/internal/model"
	"github.com/jackc/pgx/v5"
)

var ErrAPIKeyNotFound = errors.New("api key not found or revoked")

type APIKeyRepo struct {
	db *database.DB
}

func NewAPIKeyRepo(db *database.DB) *APIKeyRepo {
	return &APIKeyRepo{db: db}
}

// Authenticate validates a raw API key and returns org context for fee/auth decisions.
func (r *APIKeyRepo) Authenticate(ctx context.Context, rawKey string) (*model.AuthenticatedOrg, error) {
	hash := auth.HashAPIKey(rawKey)
	const query = `
		SELECT k.id, k.organization_id, k.key_type, k.status,
		       o.name, o.tier, o.kyc_status, o.account_type
		FROM developer_api_keys k
		INNER JOIN organizations o ON o.id = k.organization_id
		WHERE k.key_hash = $1 AND k.status = 'ACTIVE'`

	row := r.db.Pool.QueryRow(ctx, query, hash)
	var auth model.AuthenticatedOrg
	var keyType, keyStatus string
	err := row.Scan(
		&auth.APIKeyID, &auth.OrganizationID, &keyType, &keyStatus,
		&auth.OrganizationName, &auth.Tier, &auth.KYCStatus, &auth.AccountType,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAPIKeyNotFound
		}
		return nil, fmt.Errorf("api key lookup: %w", err)
	}
	auth.KeyType = keyType
	return &auth, nil
}
