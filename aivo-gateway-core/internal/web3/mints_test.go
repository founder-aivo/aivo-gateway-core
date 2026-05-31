package web3

import "testing"

func TestOutputMint_SolanaUSDC(t *testing.T) {
	got := OutputMint("solana", "USDC")
	if got != SolanaUSDC {
		t.Errorf("OutputMint = %s, want %s", got, SolanaUSDC)
	}
}
