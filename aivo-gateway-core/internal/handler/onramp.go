package handler

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/aivo/gateway/internal/cache"
	"github.com/aivo/gateway/internal/model"
	"github.com/aivo/gateway/internal/revenue"
	"github.com/aivo/gateway/internal/repository"
	"github.com/aivo/gateway/internal/service"
	"github.com/aivo/gateway/internal/validator"
	"github.com/gofiber/fiber/v2"
)

type OnrampHandler struct {
	repo   *repository.TransactionRepo
	xendit *service.XenditService
	redis  *cache.Cache
	logger *slog.Logger
}

func NewOnrampHandler(
	repo *repository.TransactionRepo,
	xendit *service.XenditService,
	redis *cache.Cache,
	logger *slog.Logger,
) *OnrampHandler {
	return &OnrampHandler{
		repo:   repo,
		xendit: xendit,
		redis:  redis,
		logger: logger,
	}
}

func (h *OnrampHandler) InitiateB2BOnramp(c *fiber.Ctx) error {
	var req model.OnrampInitRequest
	if err := c.BodyParser(&req); err != nil {
		return model.RespondError(c, fiber.StatusBadRequest,
			model.ErrCodeValidation, "Malformed JSON in request body.")
	}

	if err := h.validateOnrampRequest(&req); err != nil {
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	}

	fees := revenue.CalculateDynamicFee(req.AmountIdr, "NON_KYC")
	aivoTxID := fmt.Sprintf("tx_aivo_b2b_%d", time.Now().UnixNano()/1e6)

	switch req.PaymentMethod {
	case "QRIS":
		resp := h.buildQRISResponse(aivoTxID, fees)
		return c.Status(fiber.StatusCreated).JSON(resp)
	case "BCA", "MANDIRI", "BRI", "BNI", "CIMB":
		resp := h.buildVAResponse(aivoTxID, fees)
		return c.Status(fiber.StatusCreated).JSON(resp)
	default:
		return model.RespondError(c, fiber.StatusBadRequest,
			model.ErrCodeValidation, fmt.Sprintf("Unsupported payment method: %s", req.PaymentMethod))
	}
}

func (h *OnrampHandler) validateOnrampRequest(req *model.OnrampInitRequest) error {
	if req.AmountIdr <= 0 || req.PaymentMethod == "" ||
		req.WalletAddress == "" || req.Chain == "" || req.Token == "" {
		return fmt.Errorf("required field missing")
	}

	valid := false
	for _, m := range []string{"QRIS", "BCA", "MANDIRI", "BRI", "BNI", "CIMB"} {
		if req.PaymentMethod == m {
			valid = true
			break
		}
	}
	if !valid {
		return fmt.Errorf("invalid payment_method")
	}

	walletRule := "evm_wallet"
	if req.Chain == "solana" {
		walletRule = "solana_wallet"
	}
	if err := validator.Validate.Var(req.WalletAddress, walletRule); err != nil {
		return fmt.Errorf("invalid wallet address for chain %s", req.Chain)
	}

	return nil
}

func (h *OnrampHandler) buildQRISResponse(txID string, fees revenue.FeeBreakdown) model.OnrampInitResponse {
	return model.OnrampInitResponse{
		Status:        "INVOICE_GENERATED",
		TransactionID: txID,
		PaymentDetails: model.PaymentDetails{
			Method:   "QRIS",
			QRString: fmt.Sprintf("00020101021226680014ID%020d%s", int(fees.NetAmountIdr.InexactFloat64()*100), txID),
			ExpiryAt: int64(900),
		},
		Pricing: model.PricingDetails{
			GrossAmountIdr:        fmt.Sprintf("%.2f", fees.GrossAmountIdr.InexactFloat64()),
			AivoInfrastructureFee: fmt.Sprintf("%.2f", fees.AivoRevenueIdr.InexactFloat64()),
			NetSettlementIdr:     fmt.Sprintf("%.2f", fees.NetAmountIdr.InexactFloat64()),
		},
	}
}

func (h *OnrampHandler) buildVAResponse(txID string, fees revenue.FeeBreakdown) model.OnrampInitResponse {
	return model.OnrampInitResponse{
		Status:        "INVOICE_GENERATED",
		TransactionID: txID,
		PaymentDetails: model.PaymentDetails{
			Method:   "VIRTUAL_ACCOUNT",
			VANumber: "VA_PENDING",
			ExpiryAt: int64(900),
		},
		Pricing: model.PricingDetails{
			GrossAmountIdr:        fmt.Sprintf("%.2f", fees.GrossAmountIdr.InexactFloat64()),
			AivoInfrastructureFee: fmt.Sprintf("%.2f", fees.AivoRevenueIdr.InexactFloat64()),
			NetSettlementIdr:     fmt.Sprintf("%.2f", fees.NetAmountIdr.InexactFloat64()),
		},
	}
}
