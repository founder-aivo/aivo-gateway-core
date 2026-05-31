package service

import (
	"testing"

	"github.com/aivo/gateway/internal/model"
)

func TestIsOfframpPayoutExternalID(t *testing.T) {
	if !isOfframpPayoutExternalID("payout_aivo_123") {
		t.Error("expected payout prefix match")
	}
	if isOfframpPayoutExternalID("tx_aivo_b2b_123") {
		t.Error("invoice external_id must not match off-ramp prefix")
	}
}

func TestMapDisbursementStatus(t *testing.T) {
	tests := []struct {
		in       string
		status   string
		terminal bool
	}{
		{"COMPLETED", "COMPLETED", true},
		{"SETTLED", "COMPLETED", true},
		{"FAILED", "FAILED", true},
		{"CANCELLED", "FAILED", true},
		{"PENDING", "DISBURSING", false},
		{"PROCESSING", "DISBURSING", false},
		{"unknown", "DISBURSING", false},
	}
	for _, tt := range tests {
		st, term := mapDisbursementStatus(tt.in)
		if st != tt.status || term != tt.terminal {
			t.Errorf("mapDisbursementStatus(%q) = (%q, %v), want (%q, %v)",
				tt.in, st, term, tt.status, tt.terminal)
		}
	}
}

func TestIsOfframpCallback(t *testing.T) {
	s := &XenditService{}
	if !s.isOfframpCallback(&model.XenditCallback2{ExternalID: "payout_aivo_1"}) {
		t.Error("payout external_id")
	}
	if !s.isOfframpCallback(&model.XenditCallback2{DisbursementID: "disb_abc"}) {
		t.Error("disbursement_id")
	}
	if !s.isOfframpCallback(&model.XenditCallback2{Event: "disbursement.completed"}) {
		t.Error("disbursement event")
	}
	if s.isOfframpCallback(&model.XenditCallback2{ExternalID: "tx_aivo_b2b_1"}) {
		t.Error("on-ramp invoice must not route to off-ramp")
	}
}
