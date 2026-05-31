package model

// DisbursementParams are durable workflow inputs for on-chain settlement.
type DisbursementParams struct {
	TxID          string  `json:"tx_id"`
	WalletAddress string  `json:"wallet_address"`
	NetAmountIdr  float64 `json:"net_amount_idr"`
	TargetChain   string  `json:"target_chain"`
	TargetToken   string  `json:"target_token"`
	AivoWallet    string  `json:"aivo_wallet"`
}
