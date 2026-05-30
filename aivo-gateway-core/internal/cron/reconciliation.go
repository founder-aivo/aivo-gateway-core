package cron

import (
	"context"
	"log/slog"
	"time"

	"github.com/aivo/gateway/internal/database"
	"github.com/aivo/gateway/internal/repository"
	"github.com/aivo/gateway/internal/service"
)

// ReconciliationJob runs every interval and syncs with Xendit.
type ReconciliationJob struct {
	interval  time.Duration
	db        *database.DB
	txRepo    *repository.TransactionRepo
	xenditSvc *service.XenditService
}

// NewReconciliationJob creates a new reconciliation job.
func NewReconciliationJob(interval time.Duration, db *database.DB, txRepo *repository.TransactionRepo, xenditSvc *service.XenditService) *ReconciliationJob {
	return &ReconciliationJob{
		interval:  interval,
		db:        db,
		txRepo:    txRepo,
		xenditSvc: xenditSvc,
	}
}

// Run starts the reconciliation loop. Call in a goroutine.
func (r *ReconciliationJob) Run(ctx context.Context) {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	slog.Info("reconciliation scheduler started", "interval", r.interval.String())

	for {
		select {
		case <-ctx.Done():
			slog.Info("reconciliation scheduler stopped")
			return
		case <-ticker.C:
			if err := r.reconcile(ctx); err != nil {
				slog.Error("reconciliation pass failed", "error", err)
			}
		}
	}
}

func (r *ReconciliationJob) reconcile(ctx context.Context) error {
	slog.Info("running reconciliation pass")
	cutoff := time.Now().Add(-30 * time.Minute)

	stuckTxns, err := r.txRepo.GetStuckPendingTxns(ctx, cutoff)
	if err != nil {
		return err
	}
	slog.Info("found stuck transactions", "count", len(stuckTxns))

	for _, tx := range stuckTxns {
		// Check Xendit for real status
		xenditStatus, err := r.xenditSvc.CheckInvoiceStatus(ctx, tx.XenditInvoiceID)
		if err != nil {
			slog.Warn("xendit status check failed", "tx_id", tx.ID, "error", err)
			continue
		}

		switch xenditStatus {
		case "COMPLETED":
			if err := r.txRepo.UpdateStatus(ctx, tx.AivoTxID, "PAID"); err != nil {
				slog.Error("update PAID failed", "tx_id", tx.ID, "error", err)
				continue
			}
			slog.Info("missed callback recovered", "tx_id", tx.ID)
			// TODO: trigger DBOS workflow for on-chain disbursement
		case "EXPIRED":
			if err := r.txRepo.UpdateStatus(ctx, tx.AivoTxID, "EXPIRED"); err != nil {
				slog.Error("update EXPIRED failed", "tx_id", tx.ID, "error", err)
			}
		}
	}

	slog.Info("reconciliation pass complete", "processed", len(stuckTxns))
	return nil
}