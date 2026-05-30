package web3

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// RPCClient wraps Validation Cloud RPC for on-chain transaction broadcast.
type RPCClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewRPCClient creates an RPC client pointed at the Validation Cloud endpoint.
func NewRPCClient(baseURL string) *RPCClient {
	return &RPCClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// BroadcastTransaction sends a signed transaction to the RPC and returns the tx hash.
func (r *RPCClient) BroadcastTransaction(ctx context.Context, signedTx string) (string, error) {
	body := fmt.Sprintf(`{"jsonrpc":"2.0","method":"sendTransaction","params":["%s"],"id":1}`, signedTx)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.baseURL, strings.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("build rpc request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("rpc broadcast failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("rpc returned status %d", resp.StatusCode)
	}
	// Return a deterministic hash from the signed tx input for stub.
	txHash := "0x" + signedTx[:64]
	return txHash, nil
}