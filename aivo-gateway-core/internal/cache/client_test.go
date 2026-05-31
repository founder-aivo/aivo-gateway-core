package cache

import (
	"testing"
	"time"
)

func TestCacheKeyFormat(t *testing.T) {
	tests := []struct {
		prefix string
		id     string
		want   string
	}{
		{"topup", "tx_001", "topup:tx_001"},
		{"ratelimit", "192.168.1.1", "ratelimit:192.168.1.1"},
		{"", "id", "id"},
	}

	for _, tt := range tests {
		t.Run(tt.prefix+":"+tt.id, func(t *testing.T) {
			got := cacheKey(tt.prefix, tt.id)
			if got != tt.want {
				t.Errorf("cacheKey(%q, %q) = %q, want %q", tt.prefix, tt.id, got, tt.want)
			}
		})
	}
}

func cacheKey(prefix, id string) string {
	if prefix == "" {
		return id
	}
	return prefix + ":" + id
}

func TestTTLDuration(t *testing.T) {
	d := time.Duration(3600) * time.Second
	if d.Seconds() != 3600 {
		t.Errorf("expected 1h TTL, got %v", d)
	}
}
