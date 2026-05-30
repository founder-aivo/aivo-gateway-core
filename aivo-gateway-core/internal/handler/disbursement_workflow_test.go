package handler

import (
	"context"
	"testing"
)

func TestWorkflowSignature(t *testing.T) {
	txHash, err := CurrencyConversionWorkflow(context.Background(), "tx_aivo_test_001", "0x71C7656EC7ab88b098defB751B7401B5f6d1476B", 100000)
	if err != nil {
		t.Errorf("workflow returned error: %v", err)
	}
	if txHash == "" {
		t.Error("workflow should return a tx hash")
	}
}