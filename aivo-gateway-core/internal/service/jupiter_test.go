package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestJupiterQuoteRequest_Fields(t *testing.T) {
	req := JupiterQuoteRequest{
		InputMint:   "EPjFWdd5AufqSSqeM2qN7xQzWY2EuE92K",
		OutputMint:  "So11111111111111111111111111111111111111112",
		Amount:      100_000_000, // 100 USDC in micro units
		SlippageBps: 50,
	}
	if req.Amount != 100_000_000 {
		t.Errorf("Amount = %d, want 100_000_000", req.Amount)
	}
	if req.InputMint == "" {
		t.Error("InputMint should not be empty")
	}
	if req.OutputMint == "" {
		t.Error("OutputMint should not be empty")
	}
}

func TestJupiterQuoteResponse_Fields(t *testing.T) {
	resp := &JupiterQuoteResponse{
		InAmount:             "100000000",
		OutAmount:            "2500000000",
		OtherAmountThreshold: "2499875000",
		PriceImpactPct:       "0.01",
	}
	if resp.InAmount == "" || resp.OutAmount == "" {
		t.Error("quote amounts should be populated")
	}
}

func TestJupiterSwapRequest_Fields(t *testing.T) {
	q := &JupiterQuoteResponse{
		InAmount:             "100000000",
		OutAmount:            "2500000000",
		OtherAmountThreshold: "2499875000",
		PriceImpactPct:       "0.01",
	}
	swapReq := JupiterSwapRequest{
		QuoteResponse:     q,
		UserPublicKey:     "0x71C7656EC7ab88b098defB751B7401B5f6d1476B",
		DestinationWallet: "0x71C7656EC7ab88b098defB751B7401B5f6d1476B",
	}
	if swapReq.UserPublicKey == "" {
		t.Error("UserPublicKey should not be empty")
	}
	if swapReq.DestinationWallet == "" {
		t.Error("DestinationWallet should not be empty")
	}
}

func TestJupiterService_NewJupiterService(t *testing.T) {
	svc := NewJupiterService()
	if svc == nil {
		t.Fatal("NewJupiterService returned nil")
	}
	if svc.baseURL != JupiterBase {
		t.Errorf("baseURL = %s, want %s", svc.baseURL, JupiterBase)
	}
	if svc.httpClient == nil {
		t.Error("httpClient should not be nil")
	}
}

func TestJupiterService_GetQuote_InvalidURL(t *testing.T) {
	svc := &JupiterService{
		baseURL:    "https://invalid-host-xyz.local",
		httpClient: &http.Client{Timeout: 5 * time.Second},
	}
	ctx := context.Background()
	_, err := svc.GetQuote(ctx, JupiterQuoteRequest{
		InputMint:   "EPjFWdd5AufqSSqeM2qN7xQzWY2EuE92K",
		OutputMint:  "So11111111111111111111111111111111111111112",
		Amount:      100_000_000,
		SlippageBps: 50,
	})
	if err == nil {
		t.Error("GetQuote should error on invalid host")
	}
}

func TestJupiterService_GetQuote_AmountZero(t *testing.T) {
	svc := &JupiterService{
		baseURL:    JupiterBase,
		httpClient: &http.Client{Timeout: 5 * time.Second},
	}
	ctx := context.Background()
	// Zero amount → Jupiter returns 400 or 422
	_, err := svc.GetQuote(ctx, JupiterQuoteRequest{
		InputMint:   "EPjFWdd5AufqSSqeM2qN7xQzWY2EuE92K",
		OutputMint:  "So11111111111111111111111111111111111111112",
		Amount:      0,
		SlippageBps: 50,
	})
	if err == nil {
		t.Error("GetQuote should error on zero amount")
	}
}

func TestJupiterService_GetQuote_Success(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/quote", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Query().Get("inputMint") != "EPjFWdd5AufqSSqeM2qN7xQzWY2EuE92K" {
			t.Errorf("inputMint = %s", r.URL.Query().Get("inputMint"))
		}
		if r.URL.Query().Get("outputMint") != "So11111111111111111111111111111111111111112" {
			t.Errorf("outputMint = %s", r.URL.Query().Get("outputMint"))
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"inAmount": "100000000",
			"outAmount": "2500000000",
			"otherAmountThreshold": "2499875000",
			"priceImpactPct": "0.01"
		}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	svc := &JupiterService{
		baseURL:    srv.URL,
		httpClient: srv.Client(),
	}
	quote, err := svc.GetQuote(context.Background(), JupiterQuoteRequest{
		InputMint:   "EPjFWdd5AufqSSqeM2qN7xQzWY2EuE92K",
		OutputMint:  "So11111111111111111111111111111111111111112",
		Amount:      100_000_000,
		SlippageBps: 50,
	})
	if err != nil {
		t.Fatalf("GetQuote failed: %v", err)
	}
	if quote.InAmount != "100000000" {
		t.Errorf("InAmount = %s, want 100000000", quote.InAmount)
	}
	if quote.OutAmount != "2500000000" {
		t.Errorf("OutAmount = %s, want 2500000000", quote.OutAmount)
	}
}

func TestJupiterService_GetQuote_NonOK(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/quote", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	svc := &JupiterService{
		baseURL:    srv.URL,
		httpClient: srv.Client(),
	}
	_, err := svc.GetQuote(context.Background(), JupiterQuoteRequest{
		InputMint:   "EPjFWdd5AufqSSqeM2qN7xQzWY2EuE92K",
		OutputMint:  "So11111111111111111111111111111111111111112",
		Amount:      100_000_000,
		SlippageBps: 50,
	})
	if err == nil {
		t.Error("expected error for non-200 response")
	}
}

func TestJupiterService_GetQuote_InvalidJSON(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/quote", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`not json`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	svc := &JupiterService{
		baseURL:    srv.URL,
		httpClient: srv.Client(),
	}
	_, err := svc.GetQuote(context.Background(), JupiterQuoteRequest{
		InputMint:   "EPjFWdd5AufqSSqeM2qN7xQzWY2EuE92K",
		OutputMint:  "So11111111111111111111111111111111111111112",
		Amount:      100_000_000,
		SlippageBps: 50,
	})
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestJupiterService_BuildSwapTransaction_Success(t *testing.T) {
	mux := http.NewServeMux()
	// Exact path from jupiter.go:83 — baseURL + "/swap"
	mux.HandleFunc("/swap", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Content-Type = %s, want application/json", r.Header.Get("Content-Type"))
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"swapTransaction":"base64_encoded_tx_here"}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	svc := &JupiterService{
		baseURL:    srv.URL,
		httpClient: srv.Client(),
	}
	tx, err := svc.BuildSwapTransaction(context.Background(),
		"0x71C7656EC7ab88b098defB751B7401B5f6d1476B",
		"0xAIVOOPERATIONAL000000000000000000001",
		&JupiterQuoteResponse{
			InAmount:             "100000000",
			OutAmount:            "2500000000",
			OtherAmountThreshold: "2499875000",
			PriceImpactPct:       "0.01",
		})
	if err != nil {
		t.Fatalf("BuildSwapTransaction failed: %v", err)
	}
	if tx != "base64_encoded_tx_here" {
		t.Errorf("tx = %s, want base64_encoded_tx_here", tx)
	}
}

func TestJupiterService_BuildSwapTransaction_NonOK(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v6/swap", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	svc := &JupiterService{
		baseURL:    srv.URL,
		httpClient: srv.Client(),
	}
	_, err := svc.BuildSwapTransaction(context.Background(),
		"0x71C7656EC7ab88b098defB751B7401B5f6d1476B",
		"0xAIVOOPERATIONAL000000000000000000001",
		&JupiterQuoteResponse{InAmount: "100000000", OutAmount: "2500000000"})
	if err == nil {
		t.Error("expected error for non-200 swap response")
	}
}

func TestJupiterService_BuildSwapTransaction_InvalidJSON(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v6/swap", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`not json`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	svc := &JupiterService{
		baseURL:    srv.URL,
		httpClient: srv.Client(),
	}
	_, err := svc.BuildSwapTransaction(context.Background(),
		"0x71C7656EC7ab88b098defB751B7401B5f6d1476B",
		"0xAIVOOPERATIONAL000000000000000000001",
		&JupiterQuoteResponse{InAmount: "100000000", OutAmount: "2500000000"})
	if err == nil {
		t.Error("expected error for invalid swap JSON")
	}
}