package auth

import "testing"

func TestHashAPIKey_Deterministic(t *testing.T) {
	a := HashAPIKey("pk_aivo_test_abc123")
	b := HashAPIKey("pk_aivo_test_abc123")
	if a != b {
		t.Fatalf("hash not deterministic: %s vs %s", a, b)
	}
	if len(a) != 64 {
		t.Fatalf("expected 64-char sha256 hex, got %d", len(a))
	}
}
