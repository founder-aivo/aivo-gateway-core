package handler

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestCallbackHandler_verifySignature(t *testing.T) {
	secret := "test-secret-123"

	tests := []struct {
		name      string
		body      []byte
		token     string
		signature string
		want      bool
	}{
		{
			name:      "token matches secret",
			body:      []byte(`{"external_id":"tx_001"}`),
			token:     secret,
			signature: "",
			want:      true,
		},
		{
			name:      "hmac signature matches",
			body:      []byte(`{"external_id":"tx_001"}`),
			token:     "",
			signature: makeSignature(secret, []byte(`{"external_id":"tx_001"}`)),
			want:      true,
		},
		{
			name:      "wrong hmac signature",
			body:      []byte(`{"external_id":"tx_001"}`),
			token:     "",
			signature: "sha256=wrongsignature",
			want:      false,
		},
		{
			name:      "empty token and signature",
			body:      []byte(`{"external_id":"tx_001"}`),
			token:     "",
			signature: "",
			want:      false,
		},
		{
			name:      "token matches but wrong body",
			body:      []byte(`{"external_id":"tx_002"}`),
			token:     secret,
			signature: "",
			want:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &CallbackHandler{secret: secret}
			got := h.verifySignature(tt.body, tt.token, tt.signature)
			if got != tt.want {
				t.Errorf("verifySignature() = %v, want %v", got, tt.want)
			}
		})
	}
}

func makeSignature(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func TestCallbackHandler_verifySignature_knownValue(t *testing.T) {
	secret := "secret123"
	body := []byte(`{"id":"xendit_123","external_id":"tx_abc"}`)
	expectedMAC := hmac.New(sha256.New, []byte(secret))
	expectedMAC.Write(body)
	expected := "sha256=" + hex.EncodeToString(expectedMAC.Sum(nil))

	h := &CallbackHandler{secret: secret}
	got := h.verifySignature(body, "", expected)
	if !got {
		t.Errorf("verifySignature with valid HMAC: got %v, want true", got)
	}

	// Tampered signature
	got = h.verifySignature(body, "", "sha256=tampered")
	if got {
		t.Errorf("verifySignature with tampered HMAC: got %v, want false", got)
	}
}