package workflow

import (
	"sync"

	"github.com/aivo/gateway/internal/cache"
	"github.com/aivo/gateway/internal/database"
)

var (
	runtimeMu        sync.RWMutex
	runtimeDB        *database.DB
	runtimeCache     *cache.Cache
	runtimeSolanaRPC string
)

// SetRuntime wires Postgres, Redis, and Solana RPC for durable workflow steps.
func SetRuntime(db *database.DB, c *cache.Cache, solanaRPCURL string) {
	runtimeMu.Lock()
	defer runtimeMu.Unlock()
	runtimeDB = db
	runtimeCache = c
	runtimeSolanaRPC = solanaRPCURL
}

func getSolanaRPC() string {
	runtimeMu.RLock()
	defer runtimeMu.RUnlock()
	return runtimeSolanaRPC
}

func getDB() *database.DB {
	runtimeMu.RLock()
	defer runtimeMu.RUnlock()
	return runtimeDB
}

func getCache() *cache.Cache {
	runtimeMu.RLock()
	defer runtimeMu.RUnlock()
	return runtimeCache
}
