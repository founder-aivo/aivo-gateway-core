package web3

import (
	"context"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestValidateTxHashFormat(t *testing.T) {
	err := validateTxHashFormat(
		"0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
		"base",
	)
	if err != nil {
		t.Fatalf("valid evm hash: %v", err)
	}
	err = validateTxHashFormat("short", "solana")
	if err == nil {
		t.Fatal("expected error for short solana sig")
	}
}

func TestMinTokenUnits(t *testing.T) {
	u := minTokenUnits(160000, 16000)
	if u.Cmp(big.NewInt(9500000)) != 0 {
		t.Fatalf("min units = %s, want 9500000 (95 USDC)", u.String())
	}
}

func TestVerifyDeposit_EVM_MockRPC(t *testing.T) {
	deposit := "0xAivoDeposit00000000000000000000000001"
	contract := evmTokenContracts["base"]["USDC"]
	depositTopic := addressToTopic(deposit)

	amountHex := "0x0000000000000000000000000000000000000000000000000000000005f5e100" // 100 USDC
	receipt := evmReceipt{
		Status: "0x1",
		Logs: []evmLog{
			{
				Address: contract,
				Topics: []string{
					erc20TransferTopic,
					"0x0000000000000000000000000000000000000000000000000000000000000001",
					depositTopic,
				},
				Data: amountHex,
			},
		},
	}
	receiptJSON, _ := json.Marshal(receipt)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"jsonrpc": "2.0",
			"id":      1,
			"result":  json.RawMessage(receiptJSON),
		})
	}))
	defer srv.Close()

	v := NewOfframpTxVerifier(deposit, srv.URL, "", false, 16000)
	err := v.VerifyDeposit(context.Background(), OfframpVerifyInput{
		TxHash:         "0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		Chain:          "base",
		Token:          "USDC",
		GrossAmountIdr: 1_500_000,
	})
	if err != nil {
		t.Fatalf("VerifyDeposit: %v", err)
	}
}

func TestVerifyDeposit_Skip(t *testing.T) {
	v := NewOfframpTxVerifier("", "", "", true, 16000)
	if err := v.VerifyDeposit(context.Background(), OfframpVerifyInput{
		TxHash: "0xabc",
		Chain:  "base",
		Token:  "USDC",
	}); err != nil {
		t.Fatalf("skip verify: %v", err)
	}
}
