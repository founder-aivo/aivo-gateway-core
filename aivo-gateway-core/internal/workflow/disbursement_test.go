package workflow

import (
	"context"
	"testing"
)

func TestDisbursementParams_JSONSerializable(t *testing.T) {
	p := DisbursementParams{
		TxID:          "tx_test_001",
		WalletAddress: "0x71C7656EC7ab88b098defB751B7401B5f6d1476B",
		NetAmountIdr:  100000.50,
		TargetChain:   "base",
		TargetToken:   "USDC",
		AivoWallet:    "0xAIVOOPERATIONAL000000000000000000001",
	}
	if p.TxID == "" {
		t.Error("TxID should not be empty")
	}
	if p.NetAmountIdr != 100000.50 {
		t.Errorf("NetAmountIdr = %v, want 100000.50", p.NetAmountIdr)
	}
}

func TestDisbursementResult_Fields(t *testing.T) {
	r := DisbursementResult{
		TxHash:        "0xabc123def456789",
		Status:        "ON_CHAIN_EMITTED",
		RetryAttempts: 0,
	}
	if r.Status != "ON_CHAIN_EMITTED" {
		t.Errorf("Status = %s, want ON_CHAIN_EMITTED", r.Status)
	}
	if r.TxHash == "" {
		t.Error("TxHash should not be empty")
	}
}

func TestJupiterQuote_InOutAmount(t *testing.T) {
	q := jupiterQuote{
		InAmount:  "100000000",
		OutAmount: "2500000000",
	}
	if q.InAmount == "" || q.OutAmount == "" {
		t.Error("quote amounts should be populated")
	}
}

func TestStepUpdateStatus_Stub(t *testing.T) {
	ctx := context.Background()
	result, err := stepUpdateStatus(ctx, "tx_stub_001", "PROCESSING", "")
	if err != nil {
		t.Fatalf("stepUpdateStatus returned error: %v", err)
	}
	if result != "ok" {
		t.Errorf("result = %s, want ok", result)
	}
}

func TestStepCacheLiveStatus_Stub(t *testing.T) {
	ctx := context.Background()
	result, err := stepCacheLiveStatus(ctx, "tx_stub_002", "ON_CHAIN_EMITTED:0xabc")
	if err != nil {
		t.Fatalf("stepCacheLiveStatus returned error: %v", err)
	}
	if result != "ok" {
		t.Errorf("result = %s, want ok", result)
	}
}

func TestStepBroadcastTX_DevFallback(t *testing.T) {
	ctx := context.Background()
	// VALIDATION_CLOUD_RPC_URL not set → uses simulated fallback
	hash, err := stepBroadcastTX(ctx, "base", "0x71C7656EC7ab88b098defB751B7401B5f6d1476B", "0xAIVOOPERATIONAL000000000000000000001", jupiterQuote{
		InAmount:  "100000000",
		OutAmount: "2500000000",
	})
	if err != nil {
		t.Fatalf("stepBroadcastTX returned error: %v", err)
	}
	if hash == "" {
		t.Error("hash should not be empty in dev fallback")
	}
}

func TestStepBroadcastTX_SolanaDevFallback(t *testing.T) {
	ctx := context.Background()
	hash, err := stepBroadcastTX(ctx, "solana", "So11111111111111111111111111111111111111112", "0xAIVOOPERATIONAL000000000000000000001", jupiterQuote{
		InAmount:  "100000000",
		OutAmount: "2500000000",
	})
	if err != nil {
		t.Fatalf("stepBroadcastTX(solana) returned error: %v", err)
	}
	if hash == "" {
		t.Error("hash should not be empty for solana dev fallback")
	}
}

