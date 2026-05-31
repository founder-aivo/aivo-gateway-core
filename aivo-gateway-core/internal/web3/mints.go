package web3

// Well-known mainnet mint addresses for disbursement routing.
const (
	SolanaUSDC = "EPjFWdd5AufqSSqeM2qN1xKpzKWjV3Bp1p2jQe8pfwang7u8pQe6JCf2mEpjFWdd5AufqSSqeM2qN1xKpzKWjV3Bp1"
	SolanaUSDT = "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB"
	BaseUSDC   = "0x833589fCD6eDb6E08f4c7C32D6f7b9a6b9d1c4e0"
)

// OutputMint returns Jupiter output mint for chain + token.
func OutputMint(chain, token string) string {
	switch chain {
	case "solana":
		if token == "USDT" {
			return SolanaUSDT
		}
		return SolanaUSDC
	default:
		return SolanaUSDC
	}
}

// InputMint returns USDC input mint for the source chain liquidity path.
func InputMint(chain string) string {
	if chain == "solana" {
		return SolanaUSDC
	}
	return BaseUSDC
}
