package repository

import (
	"context"
	"fmt"

	"github.com/aivo/gateway/internal/database"
	"github.com/aivo/gateway/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type BankAccountRepo struct {
	db *database.DB
}

func NewBankAccountRepo(db *database.DB) *BankAccountRepo {
	return &BankAccountRepo{db: db}
}

func (r *BankAccountRepo) CountByOrganization(ctx context.Context, orgID string) (int, error) {
	const q = `SELECT COUNT(*) FROM registered_bank_accounts WHERE organization_id = $1`
	var n int
	err := r.db.Pool.QueryRow(ctx, q, orgID).Scan(&n)
	return n, err
}

func (r *BankAccountRepo) Create(ctx context.Context, acct *model.BankAccount) error {
	if acct.ID == "" {
		acct.ID = uuid.New().String()
	}
	const q = `
		INSERT INTO registered_bank_accounts (id, organization_id, bank_code, account_number, account_name)
		VALUES ($1, $2, $3, $4, $5)`
	_, err := r.db.Pool.Exec(ctx, q, acct.ID, acct.OrganizationID, acct.BankCode, acct.AccountNumber, acct.AccountName)
	if err != nil {
		return fmt.Errorf("insert bank account: %w", err)
	}
	return nil
}

func (r *BankAccountRepo) ListByOrganization(ctx context.Context, orgID string) ([]model.BankAccount, error) {
	const q = `
		SELECT id, organization_id, bank_code, account_number, account_name, created_at
		FROM registered_bank_accounts WHERE organization_id = $1 ORDER BY created_at ASC`
	rows, err := r.db.Pool.Query(ctx, q, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.BankAccount
	for rows.Next() {
		var a model.BankAccount
		if err := rows.Scan(&a.ID, &a.OrganizationID, &a.BankCode, &a.AccountNumber, &a.AccountName, &a.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

func (r *BankAccountRepo) GetByID(ctx context.Context, orgID, accountID string) (*model.BankAccount, error) {
	const q = `
		SELECT id, organization_id, bank_code, account_number, account_name, created_at
		FROM registered_bank_accounts WHERE id = $1 AND organization_id = $2`
	row := r.db.Pool.QueryRow(ctx, q, accountID, orgID)
	var a model.BankAccount
	err := row.Scan(&a.ID, &a.OrganizationID, &a.BankCode, &a.AccountNumber, &a.AccountName, &a.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("bank account not found")
		}
		return nil, err
	}
	return &a, nil
}
