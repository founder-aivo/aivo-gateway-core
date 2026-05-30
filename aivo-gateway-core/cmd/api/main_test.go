package main

import (
	"os"
	"testing"

	"github.com/aivo/gateway/internal/config"
)

func TestConfig_LoadPanicsOnMissingRequired(t *testing.T) {
	// Save and restore the required DATABASE_URL env var
	orig := os.Getenv("DATABASE_URL")
	defer func() {
		if orig != "" {
			os.Setenv("DATABASE_URL", orig)
		} else {
			os.Unsetenv("DATABASE_URL")
		}
	}()
	os.Unsetenv("DATABASE_URL")

	didPanic := false
	func() {
		defer func() {
			if r := recover(); r != nil {
				didPanic = true
			}
		}()
		// config.Load() panics if DATABASE_URL is missing (required env var)
		_ = config.Load()
	}()

	if !didPanic {
		t.Error("expected Load() to panic on missing DATABASE_URL")
	}
}
