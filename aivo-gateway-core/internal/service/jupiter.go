package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const JupiterBase = "https://quote-api.jup.ag/v6"

type JupiterQuoteRequest struct {
	InputMint   string `json:"inputMint"`
	OutputMint  string `json:"outputMint"`
	Amount      int64  `json:"amount"`
	SlippageBps int    `json:"slippageBps"`
}

type JupiterQuoteResponse struct {
	InAmount             string `json:"inAmount"`
	OutAmount            string `json:"outAmount"`
	OtherAmountThreshold string `json:"otherAmountThreshold"`
	PriceImpactPct       string `json:"priceImpactPct"`
}

type JupiterSwapRequest struct {
	QuoteResponse     interface{} `json:"quoteResponse"`
	UserPublicKey     string      `json:"userPublicKey"`
	DestinationWallet string      `json:"destinationWallet"`
}

type JupiterSwapResponse struct {
	SwapTransaction string `json:"swapTransaction"`
}

type JupiterService struct {
	baseURL    string
	httpClient *http.Client
}

func NewJupiterService() *JupiterService {
	return &JupiterService{
		baseURL: JupiterBase,
		httpClient: &http.Client{Timeout: 5 * time.Second},
	}
}

func (j *JupiterService) GetQuote(ctx context.Context, req JupiterQuoteRequest) (*JupiterQuoteResponse, error) {
	url := j.baseURL + "/quote?" +
		"inputMint=" + req.InputMint +
		"&outputMint=" + req.OutputMint +
		"&amount=" + fmt.Sprintf("%d", req.Amount) +
		"&slippageBps=" + fmt.Sprintf("%d", req.SlippageBps)

	httpReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	resp, err := j.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("jupiter quote api failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("jupiter quote returned %d", resp.StatusCode)
	}

	var quote JupiterQuoteResponse
	if err := json.NewDecoder(resp.Body).Decode(&quote); err != nil {
		return nil, fmt.Errorf("decode jupiter quote: %w", err)
	}
	return &quote, nil
}

func (j *JupiterService) BuildSwapTransaction(ctx context.Context, userWallet, aivoWallet string, quote *JupiterQuoteResponse) (string, error) {
	payload := map[string]interface{}{
		"quoteResponse":     quote,
		"userPublicKey":     aivoWallet,
		"destinationWallet": userWallet,
	}
	body, _ := json.Marshal(payload)

	httpReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, j.baseURL+"/swap", bytes.NewBuffer(body))
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := j.httpClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("jupiter swap api failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("jupiter swap returned %d", resp.StatusCode)
	}

	var swapResp JupiterSwapResponse
	if err := json.NewDecoder(resp.Body).Decode(&swapResp); err != nil {
		return "", fmt.Errorf("decode jupiter swap response: %w", err)
	}
	return swapResp.SwapTransaction, nil
}