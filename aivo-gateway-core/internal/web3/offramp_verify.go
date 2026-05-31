package web3

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"time"
)

// ERC-20 Transfer(address,address,uint256)
const erc20TransferTopic = "0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"

var evmTokenContracts = map[string]map[string]string{
	"base": {
		"USDC": "0x833589fCD6eDb6E08f4c7C32D6f7b9a6b9d1c4e0",
		"USDT": "0xfde4C96c8593536E31F229EA991DDF875cEb6F2e",
	},
	"polygon": {
		"USDC": "0x3c499c542cEF5E3811e1192ce70d8cC03d5c3359",
		"USDT": "0xc2132D05D31c914a87C6611C10748AEb04B58e8F",
	},
}

var solanaTokenMints = map[string]string{
	"USDC": "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v",
	"USDT": "Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB",
}

// OfframpVerifyInput describes an incoming crypto deposit to verify before fiat disburse.
type OfframpVerifyInput struct {
	TxHash         string
	Chain          string
	Token          string
	GrossAmountIdr float64
}

// OfframpTxVerifier checks on-chain deposits to the AIVO operational wallet.
type OfframpTxVerifier struct {
	depositAddress string
	rpcBase        string
	rpcSolana      string
	idrPerUSDC     float64
	skipVerify     bool
	httpClient     *http.Client
}

func NewOfframpTxVerifier(
	depositAddress, rpcBase, rpcSolana string,
	skipVerify bool,
	idrPerUSDC float64,
) *OfframpTxVerifier {
	if idrPerUSDC <= 0 {
		idrPerUSDC = 16000
	}
	return &OfframpTxVerifier{
		depositAddress: strings.TrimSpace(depositAddress),
		rpcBase:        strings.TrimSpace(rpcBase),
		rpcSolana:      strings.TrimSpace(rpcSolana),
		idrPerUSDC:     idrPerUSDC,
		skipVerify:     skipVerify,
		httpClient:     &http.Client{Timeout: 20 * time.Second},
	}
}

// VerifyDeposit ensures tx_hash reflects a successful token transfer to the deposit wallet.
func (v *OfframpTxVerifier) VerifyDeposit(ctx context.Context, in OfframpVerifyInput) error {
	if v.skipVerify {
		return nil
	}
	if v.depositAddress == "" {
		return fmt.Errorf("AIVO operational deposit address not configured")
	}
	if err := validateTxHashFormat(in.TxHash, in.Chain); err != nil {
		return err
	}

	chain := strings.ToLower(strings.TrimSpace(in.Chain))
	token := strings.ToUpper(strings.TrimSpace(in.Token))
	minUnits := minTokenUnits(in.GrossAmountIdr, v.idrPerUSDC)

	switch chain {
	case "base", "polygon":
		if v.rpcBase == "" {
			return fmt.Errorf("RPC_BASE_URL required for %s off-ramp verification", chain)
		}
		return v.verifyEVMERC20(ctx, v.rpcBase, in.TxHash, chain, token, minUnits)
	case "solana":
		if v.rpcSolana == "" {
			return fmt.Errorf("RPC_SOLANA_URL or VALIDATION_CLOUD_RPC_URL required for solana verification")
		}
		return v.verifySolanaSPL(ctx, in.TxHash, token, minUnits)
	default:
		return fmt.Errorf("unsupported source_chain: %s", in.Chain)
	}
}

func validateTxHashFormat(txHash, chain string) error {
	h := strings.TrimSpace(txHash)
	if h == "" {
		return fmt.Errorf("tx_hash is required")
	}
	switch strings.ToLower(chain) {
	case "base", "polygon":
		if !strings.HasPrefix(h, "0x") || len(h) != 66 {
			return fmt.Errorf("invalid EVM transaction hash")
		}
	case "solana":
		if len(h) < 80 || len(h) > 90 {
			return fmt.Errorf("invalid Solana transaction signature")
		}
	default:
		return fmt.Errorf("unsupported chain for tx_hash validation")
	}
	return nil
}

func minTokenUnits(grossIdr, idrPerUSDC float64) *big.Int {
	// 5% tolerance below gross IDR → USDC (6 decimals).
	usd := (grossIdr / idrPerUSDC) * 0.95
	micro := new(big.Float).SetFloat64(usd * 1_000_000)
	out, _ := micro.Int(nil)
	if out.Sign() <= 0 {
		return big.NewInt(1)
	}
	return out
}

func (v *OfframpTxVerifier) verifyEVMERC20(ctx context.Context, rpcURL, txHash, chain, token string, minUnits *big.Int) error {
	contracts, ok := evmTokenContracts[chain]
	if !ok {
		return fmt.Errorf("no token contracts for chain %s", chain)
	}
	contract, ok := contracts[token]
	if !ok {
		return fmt.Errorf("unsupported token %s on %s", token, chain)
	}

	var receipt evmReceipt
	if err := v.jsonRPC(ctx, rpcURL, "eth_getTransactionReceipt", []any{txHash}, &receipt); err != nil {
		return fmt.Errorf("fetch receipt: %w", err)
	}
	if receipt.Status != "0x1" {
		return fmt.Errorf("transaction not successful on-chain")
	}

	depositTopic := addressToTopic(v.depositAddress)
	contractLower := strings.ToLower(contract)

	received := big.NewInt(0)
	for _, log := range receipt.Logs {
		if strings.ToLower(log.Address) != contractLower {
			continue
		}
		if len(log.Topics) < 3 || log.Topics[0] != erc20TransferTopic {
			continue
		}
		if !strings.EqualFold(log.Topics[2], depositTopic) {
			continue
		}
		amt := hexToBigInt(log.Data)
		received.Add(received, amt)
	}
	if received.Sign() == 0 || received.Cmp(minUnits) < 0 {
		return fmt.Errorf("insufficient %s transfer to deposit wallet", token)
	}
	return nil
}

func (v *OfframpTxVerifier) verifySolanaSPL(ctx context.Context, signature, token string, minUnits *big.Int) error {
	mint, ok := solanaTokenMints[token]
	if !ok {
		return fmt.Errorf("unsupported solana token: %s", token)
	}

	var result solanaTxResult
	params := []any{
		signature,
		map[string]any{
			"encoding":                       "jsonParsed",
			"maxSupportedTransactionVersion": 0,
		},
	}
	if err := v.jsonRPC(ctx, v.rpcSolana, "getTransaction", params, &result); err != nil {
		return fmt.Errorf("fetch solana transaction: %w", err)
	}
	if result.Meta == nil || result.Meta.Err != nil {
		return fmt.Errorf("solana transaction failed on-chain")
	}

	pre := map[string]float64{}
	for _, bal := range result.Meta.PreTokenBalances {
		if bal.Mint != mint || !strings.EqualFold(bal.Owner, v.depositAddress) {
			continue
		}
		if bal.UITokenAmount != nil {
			pre[bal.Mint] = bal.UITokenAmount.UIAmount
		}
	}
	var received float64
	for _, bal := range result.Meta.PostTokenBalances {
		if bal.Mint != mint {
			continue
		}
		if !strings.EqualFold(bal.Owner, v.depositAddress) {
			continue
		}
		postAmt := 0.0
		if bal.UITokenAmount != nil {
			postAmt = bal.UITokenAmount.UIAmount
		}
		received += postAmt - pre[bal.Mint]
	}
	// Compare using UI amount (USDC has 6 decimals).
	minUI := new(big.Float).SetInt(minUnits)
	minUI.Quo(minUI, big.NewFloat(1_000_000))
	minFloat, _ := minUI.Float64()
	if received < minFloat {
		return fmt.Errorf("insufficient %s transfer to deposit wallet", token)
	}
	return nil
}

type jsonRPCRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int    `json:"id"`
	Method  string `json:"method"`
	Params  []any  `json:"params"`
}

type jsonRPCResponse struct {
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (v *OfframpTxVerifier) jsonRPC(ctx context.Context, rpcURL, method string, params []any, dest any) error {
	body, _ := json.Marshal(jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  method,
		Params:  params,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, rpcURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := v.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	var envelope jsonRPCResponse
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return err
	}
	if envelope.Error != nil {
		return fmt.Errorf("rpc error: %s", envelope.Error.Message)
	}
	if envelope.Result == nil || string(envelope.Result) == "null" {
		return fmt.Errorf("rpc returned null result")
	}
	return json.Unmarshal(envelope.Result, dest)
}

type evmReceipt struct {
	Status string       `json:"status"`
	Logs   []evmLog     `json:"logs"`
}

type evmLog struct {
	Address string   `json:"address"`
	Topics  []string `json:"topics"`
	Data    string   `json:"data"`
}

type solanaTxResult struct {
	Meta *solanaMeta `json:"meta"`
}

type solanaMeta struct {
	Err               any                  `json:"err"`
	PreTokenBalances  []solanaTokenBalance `json:"preTokenBalances"`
	PostTokenBalances []solanaTokenBalance `json:"postTokenBalances"`
}

type solanaTokenBalance struct {
	Owner         string              `json:"owner"`
	Mint          string              `json:"mint"`
	UITokenAmount *solanaUITokenAmount `json:"uiTokenAmount"`
}

type solanaUITokenAmount struct {
	UIAmount float64 `json:"uiAmount"`
}

func addressToTopic(addr string) string {
	a := strings.TrimPrefix(strings.ToLower(addr), "0x")
	return "0x" + strings.Repeat("0", 24) + a
}

func hexToBigInt(hexData string) *big.Int {
	h := strings.TrimPrefix(hexData, "0x")
	if h == "" {
		return big.NewInt(0)
	}
	n := new(big.Int)
	n.SetString(h, 16)
	return n
}
