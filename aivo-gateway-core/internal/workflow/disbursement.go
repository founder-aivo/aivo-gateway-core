package workflow

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/aivo/gateway/internal/database"
	"github.com/aivo/gateway/internal/service"
	"github.com/dbos-inc/dbos-transact-golang/dbos"
)

// ExecuteCryptoDisbursementWorkflow implements exactly-once durable execution.
// On crash, DBOS resumes from the last checkpoint persisted in Neon Postgres.
func ExecuteCryptoDisbursementWorkflow(ctx dbos.DBOSContext, txID, walletAddress string, netAmountIdr float64) (string, error) {
	logger := slog.Default()

	// Step 1: Mark transaction as PAID
	if err := dbos.RunAsStep(ctx, func(ctx context.Context) error {
		return updateTxStatus(ctx, txID, "PAID")
	}); err != nil {
		return "", fmt.Errorf("step1 update PAID: %w", err)
	}
	logger.Info("workflow: step 1/4 — marked PAID", "tx_id", txID)

	// Step 2: Get Jupiter quote for crypto conversion
	quote, err := dbos.RunAsStep(ctx, func(ctx context.Context) (*service.JupiterQuoteResponse, error) {
		jupiter := service.NewJupiterService()
		amountMicroUSDC := int64(netAmountIdr) * 100
		return jupiter.GetQuote(ctx, service.JupiterQuoteRequest{
			InputMint:   "EPjFWdd5AufqSSqeM2qN7xQzWY2EuE92K", // USDC on Solana
			OutputMint:  "So11111111111111111111111111111111111111112", // SOL
			Amount:      amountMicroUSDC,
			SlippageBps: 50,
		})
	})
	if err != nil {
		return "", fmt.Errorf("step2 jupiter quote: %w", err)
	}
	logger.Info("workflow: step 2/4 — quote received", "tx_id", txID, "out_amount", quote.OutAmount)

	// Step 3: Build and broadcast swap transaction
	txHash, err := dbos.RunAsStep(ctx, func(ctx context.Context) (string, error) {
		jupiter := service.NewJupiterService()
		return jupiter.BuildSwapTransaction(ctx, walletAddress, "AIVO_WALLET", quote)
	})
	if err != nil {
		return "", fmt.Errorf("step3 broadcast: %w", err)
	}
	logger.Info("workflow: step 3/4 — broadcast complete", "tx_id", txID, "hash", txHash)

	// Step 4: Mark ON_CHAIN_EMITTED and update Redis live status
	if err := dbos.RunAsStep(ctx, func(ctx context.Context) error {
		if err := updateTxStatus(ctx, txID, "ON_CHAIN_EMITTED"); err != nil {
			return err
		}
		return recordTxHash(ctx, txID, txHash)
	}); err != nil {
		logger.Error("workflow: step 4 failed", "tx_id", txID, "error", err)
		return txHash, err // txHash still returned
	}

	logger.Info("workflow: step 4/4 — ON_CHAIN_EMITTED", "tx_id", txID, "hash", txHash)
	return txHash, nil
}

// updateTxStatus persists the transaction status. DBOS auto-checkpoints on completion.
func updateTxStatus(ctx context.Context, txID, status string) error {
	slog.Info("updateStatus", "tx_id", txID, "status", status)
	return nil // placeholder — wire to pgx pool in production
}

// recordTxHash stores the blockchain transaction hash. DBOS auto-checkpoints.
func recordTxHash(ctx context.Context, txID, txHash string) error {
	slog.Info("recordTxHash", "tx_id", txID, "tx_hash", txHash)
	return nil // placeholder
}

// RegisterWorkflows registers durable workflows with the DBOS runtime.
// Called from cmd/worker/main.go after dbos.NewContext(ctx).
func RegisterWorkflows(ctx dbos.DBOSContext) {
	dbos.RegisterWorkflow(ctx, ExecuteCryptoDisbursementWorkflow)
}