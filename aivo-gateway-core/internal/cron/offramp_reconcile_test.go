package cron

import "testing"

func TestMapOfframpStatus(t *testing.T) {
	tests := []struct {
		in       string
		status   string
		terminal bool
	}{
		{"COMPLETED", "COMPLETED", true},
		{"FAILED", "FAILED", true},
		{"PENDING", "DISBURSING", false},
	}
	for _, tt := range tests {
		st, term := mapOfframpStatus(tt.in)
		if st != tt.status || term != tt.terminal {
			t.Errorf("mapOfframpStatus(%q) = (%q,%v), want (%q,%v)",
				tt.in, st, term, tt.status, tt.terminal)
		}
	}
}
