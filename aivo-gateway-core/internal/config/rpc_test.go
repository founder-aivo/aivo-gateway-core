package config

import "testing"

func TestConfig_SolanaRPCURL(t *testing.T) {
	cfg := &Config{
		ValidationCloudRPCURL: "https://validation.cloud/solana",
		RPCSolanaURL:          "https://api.mainnet-beta.solana.com",
	}
	if got := cfg.SolanaRPCURL(); got != cfg.ValidationCloudRPCURL {
		t.Fatalf("SolanaRPCURL() = %q, want validation cloud first", got)
	}
	cfg.ValidationCloudRPCURL = ""
	if got := cfg.SolanaRPCURL(); got != cfg.RPCSolanaURL {
		t.Fatalf("SolanaRPCURL() = %q, want fallback RPC_SOLANA_URL", got)
	}
}
