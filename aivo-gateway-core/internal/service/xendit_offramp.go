package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/aivo/gateway/internal/model"
	"github.com/aivo/gateway/internal/repository"
)

const offrampPayoutIDPrefix = "payout_aivo_"

func (s *XenditService) WithOfframpRepo(repo *repository.OfframpRepo) {
	s.offrampRepo = repo
}

func isOfframpPayoutExternalID(externalID string) bool {
	return strings.HasPrefix(externalID, offrampPayoutIDPrefix)
}

// mapDisbursementStatus maps Xendit disbursement status to AIVO off-ramp ledger status.
// Returns terminal=true when no further state transitions are expected.
func mapDisbursementStatus(xenditStatus string) (aivoStatus string, terminal bool) {
	switch strings.ToUpper(strings.TrimSpace(xenditStatus)) {
	case "COMPLETED", "SETTLED", "SUCCEEDED":
		return "COMPLETED", true
	case "FAILED", "CANCELLED", "REJECTED", "REVERSED", "VOIDED":
		return "FAILED", true
	case "PENDING", "PROCESSING", "ACCEPTED", "DISBURSING":
		return "DISBURSING", false
	default:
		return "DISBURSING", false
	}
}

func (s *XenditService) isOfframpCallback(cb *model.XenditCallback2) bool {
	if isOfframpPayoutExternalID(cb.ExternalID) {
		return true
	}
	if cb.DisbursementID != "" {
		return true
	}
	return strings.Contains(strings.ToLower(cb.Event), "disburse")
}

func (s *XenditService) resolveOfframpPayout(ctx context.Context, cb *model.XenditCallback2) (*model.OfframpPayout, error) {
	if isOfframpPayoutExternalID(cb.ExternalID) {
		return s.offrampRepo.GetByAivoPayoutID(ctx, cb.ExternalID)
	}
	xenditID := cb.DisbursementID
	if xenditID == "" {
		xenditID = cb.ID
	}
	if xenditID != "" {
		return s.offrampRepo.GetByXenditDisburseID(ctx, xenditID)
	}
	return nil, fmt.Errorf("offramp callback missing payout identifiers")
}

func (s *XenditService) handleOfframpDisbursementCallback(
	ctx context.Context,
	cb *model.XenditCallback2,
) (*model.XenditCallbackResponse, error) {
	if s.offrampRepo == nil {
		return nil, fmt.Errorf("offramp repository not configured")
	}

	payout, err := s.resolveOfframpPayout(ctx, cb)
	if err != nil {
		return nil, fmt.Errorf("lookup offramp payout: %w", err)
	}

	target, terminal := mapDisbursementStatus(cb.Status)
	event := "OFFRAMP_DISBURSEMENT_" + target

	if terminal {
		switch target {
		case "COMPLETED":
			if payout.Status != "COMPLETED" {
				if err := s.offrampRepo.MarkCompleted(ctx, payout.AivoPayoutID); err != nil {
					return nil, fmt.Errorf("mark offramp completed: %w", err)
				}
			}
		case "FAILED":
			if payout.Status != "FAILED" && payout.Status != "COMPLETED" {
				if err := s.offrampRepo.MarkFailed(ctx, payout.AivoPayoutID); err != nil {
					return nil, fmt.Errorf("mark offramp failed: %w", err)
				}
			}
		}
	} else if payout.Status == "PENDING_DISBURSE" {
		_ = s.offrampRepo.UpdateStatus(ctx, payout.AivoPayoutID, target)
	}

	s.logger.Info("offramp disbursement callback processed",
		"aivo_payout_id", payout.AivoPayoutID,
		"xendit_status", cb.Status,
		"aivo_status", target,
		"terminal", terminal,
	)

	return &model.XenditCallbackResponse{
		Received: true,
		Event:    event,
	}, nil
}
