package workflow

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/aivo/gateway/internal/model"
	"github.com/aivo/gateway/internal/repository"
	"github.com/aivo/gateway/internal/service"
	"github.com/aivo/gateway/internal/web3"
	"github.com/dbos-inc/dbos-transact-golang/dbos"
)

// DisbursementParams is an alias for the shared model type.
type DisbursementParams = model.DisbursementParams

// DisbursementResult is the durable output persisted by DBOS on completion.
type DisbursementResult struct {
	TxHash        string `json:"tx_hash"`
	Status        string `json:"status"`
	RetryAttempts int    `json:"retry_attempts"`
}

// ExecuteDisbursement is the top-level DBOS durable workflow.
// On crash, DBOS restores params and resumes from the last completed step.
func ExecuteDisbursement(ctx dbos.DBOSContext, p DisbursementParams) (DisbursementResult, error) {
	logger := slog.Default()

	logger.Info("disbursement workflow: starting", "tx_id", p.TxID)

	// Step 1: Mark ledger as PROCESSING
	_, err := dbos.RunAsStep(ctx, func(stepCtx context.Context) (string, error) {
		return stepUpdateStatus(stepCtx, p.TxID, "PROCESSING", "")
	}, dbos.WithStepName("UpdateStatus-PROCESSING"))
	if err != nil {
		return DisbursementResult{}, fmt.Errorf("step1 PROCESSING: %w", err)
	}
	logger.Info("disbursement workflow: step1 done", "tx_id", p.TxID)

	// Step 2: Fetch Jupiter quote (external API = non-deterministic → step)
	quoteResult, err := dbos.RunAsStep(ctx,
		func(stepCtx context.Context) (jupiterQuote, error) {
			return stepFetchJupiterQuote(stepCtx, p.NetAmountIdr, p.TargetChain, p.TargetToken)
		},
		dbos.WithStepName("FetchJupiterQuote"),
		dbos.WithStepMaxRetries(3),
	)
	if err != nil {
		return DisbursementResult{}, fmt.Errorf("step2 jupiter quote: %w", err)
	}
	logger.Info("disbursement workflow: step2 done", "tx_id", p.TxID, "out_amount", quoteResult.OutAmount)

	// Step 3: Build and broadcast swap tx to chain (external RPC = non-deterministic → step)
	txHash, err := dbos.RunAsStep(ctx,
		func(stepCtx context.Context) (string, error) {
			return stepBroadcastTX(stepCtx, p.TargetChain, p.WalletAddress, p.AivoWallet, quoteResult)
		},
		dbos.WithStepName("BroadcastTransaction"),
		dbos.WithStepMaxRetries(3),
		dbos.WithMaxInterval(30*time.Second),
	)
	if err != nil {
		return DisbursementResult{}, fmt.Errorf("step3 broadcast: %w", err)
	}
	logger.Info("disbursement workflow: step3 done", "tx_id", p.TxID, "hash", txHash)

	// Step 4: Mark ON_CHAIN_EMITTED in ledger
	_, err = dbos.RunAsStep(ctx, func(stepCtx context.Context) (string, error) {
		return stepUpdateStatus(stepCtx, p.TxID, "ON_CHAIN_EMITTED", txHash)
	}, dbos.WithStepName("UpdateStatus-ON_CHAIN_EMITTED"))
	if err != nil {
		return DisbursementResult{}, fmt.Errorf("step4 ON_CHAIN_EMITTED: %w", err)
	}
	logger.Info("disbursement workflow: step4 done", "tx_id", p.TxID)

	// Step 5: Cache live status in Redis (external call = non-deterministic → step)
	_, err = dbos.RunAsStep(ctx, func(stepCtx context.Context) (string, error) {
		return stepCacheLiveStatus(stepCtx, p.TxID, "ON_CHAIN_EMITTED:"+txHash)
	}, dbos.WithStepName("CacheLiveStatus"))
	if err != nil {
		logger.Error("disbursement workflow: step5 cache failed (non-fatal)", "tx_id", p.TxID, "error", err)
	}

	logger.Info("disbursement workflow: complete", "tx_id", p.TxID, "hash", txHash)
	return DisbursementResult{
		TxHash:        txHash,
		Status:        "ON_CHAIN_EMITTED",
		RetryAttempts: 0,
	}, nil
}

// ---- Step Implementations ----

type jupiterQuote struct {
	InAmount  string `json:"in_amount"`
	OutAmount string `json:"out_amount"`
}

func stepFetchJupiterQuote(ctx context.Context, netAmountIdr float64, targetChain, targetToken string) (jupiterQuote, error) {
	if targetChain != "solana" {
		// Jupiter v6 quote API is Solana-native; EVM chains use simulated broadcast path.
		return jupiterQuote{InAmount: "0", OutAmount: "0"}, nil
	}
	jupiter := service.NewJupiterService()
	amountMicroUSDC := int64(netAmountIdr*100) / 16000
	if amountMicroUSDC < 1 {
		amountMicroUSDC = 1
	}
	quote, err := jupiter.GetQuote(ctx, service.JupiterQuoteRequest{
		InputMint:    web3.InputMint(targetChain),
		OutputMint:   web3.OutputMint(targetChain, targetToken),
		Amount:       amountMicroUSDC,
		SlippageBps: 50,
	})
	if err != nil {
		return jupiterQuote{}, fmt.Errorf("jupiter quote failed: %w", err)
	}
	return jupiterQuote{InAmount: quote.InAmount, OutAmount: quote.OutAmount}, nil
}

func stepBroadcastTX(ctx context.Context, targetChain, destWallet, aivoWallet string, quote jupiterQuote) (string, error) {
	rpcURL := getSolanaRPC()
	if rpcURL == "" || targetChain != "solana" {
		return web3.SimulatedBroadcast(targetChain, destWallet, 0), nil
	}
	rpc := web3.NewRPCClient(rpcURL)
	network := "solana-mainnet"
	if strings.HasPrefix(destWallet, "0x") {
		network = "base-mainnet"
	}
	// Build swap transaction via Jupiter then broadcast
	jupiter := service.NewJupiterService()
	q := &service.JupiterQuoteResponse{
		InAmount:             quote.InAmount,
		OutAmount:            quote.OutAmount,
		OtherAmountThreshold: quote.OutAmount,
		PriceImpactPct:       "0.01",
	}
	swapTx, err := jupiter.BuildSwapTransaction(ctx, destWallet, aivoWallet, q)
	if err != nil {
		return "", fmt.Errorf("jupiter swap build failed: %w", err)
	}
	txHash, err := rpc.Broadcast(ctx, network, swapTx)
	if err != nil {
		return "", fmt.Errorf("rpc broadcast failed: %w", err)
	}
	return txHash, nil
}

func stepUpdateStatus(ctx context.Context, txID, status, txHash string) (string, error) {
	db := getDB()
	if db == nil {
		slog.Warn("stepUpdateStatus: db not wired", "tx_id", txID, "status", status)
		return "ok", nil
	}
	repo := repository.NewTransactionRepo(db)
	switch status {
	case "PROCESSING":
		// Ledger already PAID when workflow is enqueued.
		return "ok", nil
	case "ON_CHAIN_EMITTED":
		if err := repo.SetOnChainEmitted(ctx, txID, txHash); err != nil {
			return "", err
		}
	default:
		if err := repo.UpdateStatus(ctx, txID, model.TransactionStatus(status)); err != nil {
			return "", err
		}
	}
	return "ok", nil
}

func stepCacheLiveStatus(ctx context.Context, txID, value string) (string, error) {
	c := getCache()
	if c == nil {
		slog.Warn("stepCacheLiveStatus: cache not wired", "tx_id", txID)
		return "ok", nil
	}
	return "ok", c.SetWithTTL(ctx, "live_tx_status:"+txID, value, 86400)
}

// ---- Queue Workflow ----

// DisbursementQueueWorkflow enqueues N disbursement workflows from the input list.
func DisbursementQueueWorkflow(ctx dbos.DBOSContext, paramsList []DisbursementParams) (int, error) {
	queue := dbos.NewWorkflowQueue(ctx, "disbursement_queue", dbos.WithWorkerConcurrency(5))
	var handles []dbos.WorkflowHandle[DisbursementResult]
	for _, p := range paramsList {
		h, err := dbos.RunWorkflow(ctx, ExecuteDisbursement, p,
			dbos.WithQueue(queue.Name),
			dbos.WithWorkflowID("disbursement-"+p.TxID),
		)
		if err != nil {
			return 0, fmt.Errorf("enqueue %s: %w", p.TxID, err)
		}
		handles = append(handles, h)
	}
	completed := 0
	for _, h := range handles {
		_, err := h.GetResult()
		if err == nil {
			completed++
		}
	}
	return completed, nil
}

// EnqueueDisbursement enqueues a single disbursement workflow.
// Exported so cmd/worker/main.go can call it from HTTP handlers.
func EnqueueDisbursement(ctx dbos.DBOSContext, queue dbos.WorkflowQueue, params DisbursementParams) (dbos.WorkflowHandle[DisbursementResult], error) {
	return dbos.RunWorkflow(ctx, ExecuteDisbursement, params,
		dbos.WithQueue(queue.Name),
		dbos.WithWorkflowID("disbursement-"+params.TxID),
	)
}
