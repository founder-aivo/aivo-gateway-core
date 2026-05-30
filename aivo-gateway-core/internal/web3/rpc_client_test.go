package web3

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRPCClient_BroadcastTransaction(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Content-Type = %s, want application/json", r.Header.Get("Content-Type"))
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"jsonrpc":"2.0","result":"0xabc123def456","id":1}`))
	}))
	defer server.Close()

	client := NewRPCClient(server.URL)
	hash, err := client.BroadcastTransaction(context.Background(), "abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890")
	if err != nil {
		t.Fatalf("BroadcastTransaction failed: %v", err)
	}
	if hash == "" {
		t.Error("hash should not be empty")
	}
	if hash != "0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890" {
		t.Errorf("hash = %s", hash)
	}
}

func TestRPCClient_BroadcastTransaction_ServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewRPCClient(server.URL)
	_, err := client.BroadcastTransaction(context.Background(), "abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890")
	if err == nil {
		t.Error("expected error for non-200 response")
	}
}

func TestRPCClient_BroadcastTransaction_ContextCanceled(t *testing.T) {
	client := NewRPCClient("http://localhost:1")
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	_, err := client.BroadcastTransaction(ctx, "abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890")
	if err == nil {
		t.Error("expected error for canceled context")
	}
}

func TestRPCClient_NewRPCClient(t *testing.T) {
	client := NewRPCClient("https://api.validation.cloud")
	if client == nil {
		t.Fatal("NewRPCClient returned nil")
	}
	if client.baseURL != "https://api.validation.cloud" {
		t.Errorf("baseURL = %s", client.baseURL)
	}
	if client.httpClient == nil {
		t.Error("httpClient should not be nil")
	}
}