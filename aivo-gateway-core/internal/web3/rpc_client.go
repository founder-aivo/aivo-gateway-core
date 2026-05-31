package web3

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type RPCClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewRPCClient creates an RPC client pointing at the Validation Cloud endpoint.
func NewRPCClient(baseURL string) *RPCClient {
	return &RPCClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

type BroadcastRequest struct {
	Network    string `json:"network"`
	SignedTx   string `json:"signed_transaction"`
	TxDataHash string `json:"tx_data_hash,omitempty"`
}

type BroadcastResponse struct {
	TxHash    string `json:"tx_hash"`
	BlockNum  int64  `json:"block_number,omitempty"`
	Confirmed bool   `json:"confirmed"`
}

// Broadcast submits a signed transaction to the blockchain via Validation Cloud RPC.
// Returns the transaction hash on success.
func (r *RPCClient) Broadcast(ctx context.Context, network, signedTx string) (string, error) {
	reqBody := BroadcastRequest{
		Network:  network,
		SignedTx: signedTx,
	}
	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("marshal broadcast request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", r.baseURL+"/broadcast", bytes.NewBuffer(body))
	if err != nil {
		return "", fmt.Errorf("create broadcast request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("rpc call failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errBody map[string]string
		json.NewDecoder(resp.Body).Decode(&errBody)
		return "", fmt.Errorf("rpc returned %d: %v", resp.StatusCode, errBody)
	}

	var result BroadcastResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode broadcast response: %w", err)
	}
	return result.TxHash, nil
}

// SimulatedBroadcast is used when no real RPC endpoint is configured (dev/test).
func SimulatedBroadcast(network, wallet string, amount float64) string {
	return fmt.Sprintf("0x%040x", simpleHash(network+wallet+fmt.Sprintf("%f", amount)))
}

func simpleHash(s string) uint64 {
	var h uint64
	for i, c := range s {
		h = h*31 + uint64(c) + uint64(i)
	}
	return h
}
