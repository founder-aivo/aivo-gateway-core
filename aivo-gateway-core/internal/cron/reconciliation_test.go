package cron

import (
	"context"
	"testing"
	"time"
)

func TestNewReconciliationJob(t *testing.T) {
	job := NewReconciliationJob(10*time.Minute, nil, nil, nil, nil)
	if job == nil {
		t.Fatal("NewReconciliationJob returned nil")
	}
	if job.interval != 10*time.Minute {
		t.Errorf("interval = %v, want 10m", job.interval)
	}
}

func TestReconciliationJob_reconcile_nilDeps(t *testing.T) {
	job := &ReconciliationJob{}
	err := job.reconcile(context.Background())
	if err != nil {
		t.Fatalf("reconcile with nil repo: %v", err)
	}
}

func TestReconciliationJob_Run_ContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	job := &ReconciliationJob{interval: time.Millisecond}
	done := make(chan struct{})
	go func() {
		job.Run(ctx)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not exit after context cancel")
	}
}
