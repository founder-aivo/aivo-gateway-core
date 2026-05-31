package cron

import (
	"context"
	"log/slog"
	"strconv"
	"time"

	"github.com/aivo/gateway/internal/database"
	"github.com/aivo/gateway/internal/model"
	"github.com/aivo/gateway/internal/repository"
	"github.com/aivo/gateway/internal/service"
)

// ReconciliationJob runs every interval and syncs with Xendit.
type ReconciliationJob struct {
	interval    time.Duration
	db          *database.DB
	txRepo      *repository.TransactionRepo
	offrampRepo *repository.OfframpRepo
	xenditSvc   *service.XenditService
}

// NewReconciliationJob creates a new reconciliation job.
func NewReconciliationJob(
	interval time.Duration,
	db *database.DB,
	txRepo *repository.TransactionRepo,
	offrampRepo *repository.OfframpRepo,
	xenditSvc *service.XenditService,
) *ReconciliationJob {
	return &ReconciliationJob{
		interval:    interval,
		db:          db,
		txRepo:      txRepo,
		offrampRepo: offrampRepo,
		xenditSvc:   xenditSvc,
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
	if r.txRepo == nil || r.xenditSvc == nil {
		return nil
	}
	slog.Info("running reconciliation pass")
	cutoff := time.Now().Add(-30 * time.Minute)

	stuckTxns, err := r.txRepo.GetStuckPendingTxns(ctx, cutoff)
	if err != nil {
		return err
	}
	slog.Info("found stuck transactions", "count", len(stuckTxns))

	for _, tx := range stuckTxns {
		if tx.XenditInvoiceID == nil || *tx.XenditInvoiceID == "" {
			continue
		}
		xenditStatus, err := r.xenditSvc.CheckInvoiceStatus(ctx, *tx.XenditInvoiceID)
		if err != nil {
			slog.Warn("xendit status check failed", "tx_id", tx.ID, "error", err)
			continue
		}

		switch xenditStatus {
		case "COMPLETED", "PAID", "SETTLED":
			if err := r.txRepo.MarkPaid(ctx, tx.AivoTxID); err != nil {
				slog.Error("update PAID failed", "tx_id", tx.ID, "error", err)
				continue
			}
			slog.Info("missed callback recovered", "tx_id", tx.ID)
			netAmount, _ := parseDecimal(tx.NetAmountIDR)
			_, _ = r.xenditSvc.TriggerDisbursementForTx(ctx, &tx, netAmount)
		case "EXPIRED":
			if err := r.txRepo.UpdateStatus(ctx, tx.AivoTxID, model.StatusExpired); err != nil {
				slog.Error("update EXPIRED failed", "tx_id", tx.ID, "error", err)
			}
		}
	}

	if err := r.reconcileOfframp(ctx, cutoff); err != nil {
		return err
	}

	slog.Info("reconciliation pass complete", "onramp_processed", len(stuckTxns))
	return nil
}

func (r *ReconciliationJob) reconcileOfframp(ctx context.Context, cutoff time.Time) error {
	if r.offrampRepo == nil || r.xenditSvc == nil {
		return nil
	}
	stuck, err := r.offrampRepo.ListStuckDisbursing(ctx, cutoff)
	if err != nil {
		return err
	}
	if len(stuck) == 0 {
		return nil
	}
	slog.Info("found stuck off-ramp payouts", "count", len(stuck))

	for _, payout := range stuck {
		if payout.XenditDisburseID == nil || *payout.XenditDisburseID == "" {
			continue
		}
		status, err := r.xenditSvc.CheckDisbursementStatus(ctx, *payout.XenditDisburseID)
		if err != nil {
			slog.Warn("offramp disbursement status check failed",
				"payout_id", payout.AivoPayoutID, "error", err)
			continue
		}
		target, terminal := mapOfframpStatus(status)
		if !terminal {
			continue
		}
		if err := r.xenditSvc.ApplyOfframpDisbursementStatus(ctx, payout.AivoPayoutID, status); err != nil {
			slog.Error("offramp status apply failed",
				"payout_id", payout.AivoPayoutID, "error", err)
			continue
		}
		slog.Info("offramp missed callback recovered",
			"payout_id", payout.AivoPayoutID,
			"xendit_status", status,
			"aivo_status", target,
		)
	}
	return nil
}

func mapOfframpStatus(xenditStatus string) (aivoStatus string, terminal bool) {
	switch xenditStatus {
	case "COMPLETED", "SETTLED", "SUCCEEDED":
		return "COMPLETED", true
	case "FAILED", "CANCELLED", "REJECTED", "REVERSED", "VOIDED":
		return "FAILED", true
	default:
		return "DISBURSING", false
	}
}

func parseDecimal(s string) (float64, error) {
	return strconv.ParseFloat(s, 64)
}