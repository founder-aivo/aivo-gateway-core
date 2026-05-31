package repository

import (
	"context"

	"github.com/aivo/gateway/internal/database"
	"github.com/aivo/gateway/internal/model"
	"github.com/jackc/pgx/v5"
)

type OrganizationRepo struct {
	db *database.DB
}

func NewOrganizationRepo(db *database.DB) *OrganizationRepo {
	return &OrganizationRepo{db: db}
}

func (r *OrganizationRepo) GetByID(ctx context.Context, id string) (*model.Organization, error) {
	const q = `
		SELECT id, name, tier, kyc_status, account_type, created_at, updated_at
		FROM organizations WHERE id = $1`
	row := r.db.Pool.QueryRow(ctx, q, id)
	var o model.Organization
	err := row.Scan(&o.ID, &o.Name, &o.Tier, &o.KYCStatus, &o.AccountType, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, err
		}
		return nil, err
	}
	return &o, nil
}

func (r *OrganizationRepo) UpdateKYCStatus(ctx context.Context, orgID, kycStatus, accountType string) error {
	const q = `
		UPDATE organizations SET kyc_status = $2, account_type = $3, updated_at = NOW()
		WHERE id = $1`
	_, err := r.db.Pool.Exec(ctx, q, orgID, kycStatus, accountType)
	return err
}
