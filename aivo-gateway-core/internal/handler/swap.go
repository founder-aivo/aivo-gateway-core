package handler

import (
	"fmt"
	"log/slog"
	"strings"

	"github.com/aivo/gateway/internal/model"
	"github.com/aivo/gateway/internal/repository"
	"github.com/aivo/gateway/internal/revenue"
	"github.com/aivo/gateway/internal/service"
	"github.com/aivo/gateway/internal/validator"
	"github.com/gofiber/fiber/v2"
)

type SwapHandler struct {
	xendit           *service.XenditService
	txRepo           *repository.TransactionRepo
	logger           *slog.Logger
	invoiceExpirySec int
}

func NewSwapHandler(xendit *service.XenditService, txRepo *repository.TransactionRepo, logger *slog.Logger, invoiceExpiryMin int) *SwapHandler {
	if invoiceExpiryMin <= 0 {
		invoiceExpiryMin = 15
	}
	return &SwapHandler{
		xendit:           xendit,
		txRepo:           txRepo,
		logger:           logger,
		invoiceExpirySec: invoiceExpiryMin * 60,
	}
}

// ExecuteSwap handles B2C retail fiat-to-crypto (swap.aivo.sh).
// POST /v1/swap/execute
func (h *SwapHandler) ExecuteSwap(c *fiber.Ctx) error {
	var req model.SwapExecuteRequest2
	if err := c.BodyParser(&req); err != nil {
		return model.RespondError(c, fiber.StatusBadRequest,
			model.ErrCodeMalformed, "Malformed JSON in request body.")
	}

	if err := h.validateSwapRequest(&req); err != nil {
		return model.RespondError(c, fiber.StatusUnprocessableEntity,
			model.ErrCodeValidation, err.Error())
	}

	chain := strings.ToLower(req.TargetChain)
	if cb, err := h.checkChainHalt(c, chain); err != nil {
		return err
	} else if cb {
		return model.RespondError(c, fiber.StatusServiceUnavailable,
			model.ErrCodeCircuitBreaker, "Target chain is temporarily halted.")
	}

	host := string(c.Request().Host())
	if !strings.Contains(strings.ToLower(host), "swap.") {
		host = "swap.aivo.sh"
	}
	fees := revenue.CalculateDynamicFee(req.FiatAmount, revenue.ResolveFeeTier(host, "UNVERIFIED", ""))

	resp, err := h.xendit.InitiateSwap(c.UserContext(), &req, fees, h.invoiceExpirySec)
	if err != nil {
		h.logger.Error("swap execute failed", "error", err)
		return model.RespondError(c, fiber.StatusInternalServerError,
			model.ErrCodeInternal, "Swap invoice generation failed.")
	}

	return c.Status(fiber.StatusCreated).JSON(resp)
}

func (h *SwapHandler) validateSwapRequest(req *model.SwapExecuteRequest2) error {
	if req.FiatAmount <= 0 || req.PaymentMethod == "" ||
		req.DestinationWallet == "" || req.TargetChain == "" || req.TargetToken == "" {
		return fmt.Errorf("required field missing")
	}

	validMethod := false
	for _, m := range []string{"QRIS", "BCA", "MANDIRI", "BRI", "BNI"} {
		if req.PaymentMethod == m {
			validMethod = true
			break
		}
	}
	if !validMethod {
		return fmt.Errorf("invalid payment_method")
	}

	walletRule := "evm_wallet"
	if req.TargetChain == "solana" {
		walletRule = "solana_wallet"
	}
	if err := validator.Validate.Var(req.DestinationWallet, walletRule); err != nil {
		return fmt.Errorf("invalid destination_wallet for chain %s", req.TargetChain)
	}

	req.TargetChain = strings.ToLower(req.TargetChain)
	req.TargetToken = strings.ToUpper(req.TargetToken)
	return nil
}

func (h *SwapHandler) checkChainHalt(c *fiber.Ctx, chain string) (halt bool, err error) {
	if h.txRepo == nil {
		return false, nil
	}
	cb, err := h.txRepo.GetCircuitBreakerStatus(c.UserContext(), chain)
	if err != nil {
		return false, nil
	}
	return cb.HaltState, nil
}
