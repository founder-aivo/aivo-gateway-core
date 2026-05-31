//go:build integration

package repository_test

import (
	"context"
	"os"
	"testing"

	"github.com/aivo/gateway/internal/database"
	"github.com/aivo/gateway/internal/model"
	"github.com/aivo/gateway/internal/repository"
)

func integrationDB(t *testing.T) *database.DB {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = os.Getenv("NEON_DATABASE_URL")
	}
	if dsn == "" {
		t.Skip("DATABASE_URL / NEON_DATABASE_URL not set — skip integration test")
	}
	ctx := context.Background()
	db, err := database.New(ctx, dsn)
	if err != nil {
		t.Fatalf("database.New: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	t.Setenv("RUN_MIGRATIONS", "true")
	if err := database.RunMigrations(ctx, db, "db/migrations"); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}
	return db
}

func TestOfframpPayoutLifecycle_Integration(t *testing.T) {
	db := integrationDB(t)
	ctx := context.Background()

	bankRepo := repository.NewBankAccountRepo(db)
	offrampRepo := repository.NewOfframpRepo(db)

	orgID := "org_dev_local"
	acct := &model.BankAccount{
		OrganizationID: orgID,
		BankCode:       "BCA",
		AccountNumber:  "integration-test-" + t.Name(),
		AccountName:    "Integration Test",
	}
	if err := bankRepo.Create(ctx, acct); err != nil {
		t.Fatalf("bank create: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.Pool.Exec(ctx, `DELETE FROM offramp_payouts WHERE organization_id = $1`, orgID)
		_, _ = db.Pool.Exec(ctx, `DELETE FROM registered_bank_accounts WHERE id = $1`, acct.ID)
	})

	payoutID := "payout_aivo_integration_test"
	xenditID := "disb_integration_test"
	record := &model.OfframpPayout{
		OrganizationID:   orgID,
		BankAccountID:    acct.ID,
		AivoPayoutID:     payoutID,
		XenditDisburseID: &xenditID,
		SourceTxHash:     "0xintegration" + t.Name(),
		SourceChain:      "base",
		SourceToken:      "USDC",
		GrossAmountIDR:   "100000.00",
		AivoFeeIDR:       "1500.00",
		NetAmountIDR:     "98500.00",
		Status:           "DISBURSING",
	}
	if err := offrampRepo.Create(ctx, record); err != nil {
		t.Fatalf("create payout: %v", err)
	}

	got, err := offrampRepo.GetByAivoPayoutID(ctx, payoutID)
	if err != nil {
		t.Fatalf("GetByAivoPayoutID: %v", err)
	}
	if got.Status != "DISBURSING" {
		t.Fatalf("status = %q, want DISBURSING", got.Status)
	}

	if err := offrampRepo.MarkCompleted(ctx, payoutID); err != nil {
		t.Fatalf("MarkCompleted: %v", err)
	}
	got, err = offrampRepo.GetByXenditDisburseID(ctx, xenditID)
	if err != nil {
		t.Fatalf("GetByXenditDisburseID: %v", err)
	}
	if got.Status != "COMPLETED" || got.CompletedAt == nil {
		t.Fatalf("expected COMPLETED with completed_at, got %+v", got)
	}
}
