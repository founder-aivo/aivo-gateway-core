package handler

import (
	"context"
	"fmt"
	"log/slog"
)

// CurrencyConversionWorkflow handles the payment-to-onchain两步 process.
// Uses DBOS durable execution to survive crashes.
// The workflow parameter types must be serializable (primitive types OK).
func CurrencyConversionWorkflow(ctx context.Context, txID string, walletAddress string, netAmountIdr float64) (string, error) {
	logger := slog.Default()

	logger.Info("workflow: starting disbursement",
		"tx_id", txID,
		"wallet", walletAddress)

	// Step 1: Update transaction status to PAID in the ledger
	// In DBOS, use the @dbos.Ready decorator or direct SQL within transaction context
	// For Phase 1 phase-in: this placeholder will be connected to pgx pool in Phase 1 complete
	err := updateStatus(ctx, txID, "PAID", "")
	if err != nil {
		return "", fmt.Errorf("step 1 update PAID failed: %w", err)
	}
	logger.Info("workflow: step 1/3 — marked PAID", "tx_id", txID)

	// Step 2: Broadcast on-chain (placeholder for Validation Cloud RPC)
	txHash := broadcastToChain(ctx, walletAddress, netAmountIdr)
	logger.Info("workflow: step 2/3 — broadcast complete", "tx_id", txID, "hash", txHash)

	// Step 3: Update with emitted status
	err = updateStatus(ctx, txID, "ON_CHAIN_EMITTED", txHash)
	if err != nil {
		return "", fmt.Errorf("step 3 update ON_CHAIN_EMITTED failed: %w", err)
	}
	logger.Info("workflow: step 3/3 — ON_CHAIN_EMITTED", "tx_id", txID, "hash", txHash)

	return txHash, nil
}

// broadcastToChain is a placeholder for RPC broadcast.
// Replace with real Validation Cloud RPC call once Phase 1 is complete.
func broadcastToChain(ctx context.Context, wallet string, amountIdr float64) string {
	// TODO: integrate Base/Solana RPC node
	// placeholder — returns a simulated hash
	return fmt.Sprintf("0x%x", 0) // replaced with real implementation
}

// updateStatus is a placeholder DB write — will be wired to pgx in Phase 1 complete.
func updateStatus(ctx context.Context, txID, status, txHash string) error {
	// TODO: wire to pgx pool
	slog.Info("updateStatus placeholder", "tx_id", txID, "status", status, "hash", txHash)
	return nil
}