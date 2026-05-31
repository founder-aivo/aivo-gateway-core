package handler

import (
	"fmt"
	"log/slog"
	"strings"

	"github.com/aivo/gateway/internal/cache"
	"github.com/aivo/gateway/internal/config"
	"github.com/aivo/gateway/internal/middleware"
	"github.com/aivo/gateway/internal/model"
	"github.com/aivo/gateway/internal/repository"
	"github.com/aivo/gateway/internal/revenue"
	"github.com/aivo/gateway/internal/service"
	"github.com/aivo/gateway/internal/validator"
	"github.com/gofiber/fiber/v2"
)

type OnrampHandler struct {
	repo            *repository.TransactionRepo
	xendit          *service.XenditService
	redis           *cache.Cache
	logger          *slog.Logger
	invoiceExpirySec int
}

func NewOnrampHandler(
	repo *repository.TransactionRepo,
	xendit *service.XenditService,
	redis *cache.Cache,
	logger *slog.Logger,
	invoiceExpiryMin int,
) *OnrampHandler {
	if invoiceExpiryMin <= 0 {
		invoiceExpiryMin = 15
	}
	return &OnrampHandler{
		repo:             repo,
		xendit:           xendit,
		redis:            redis,
		logger:           logger,
		invoiceExpirySec: invoiceExpiryMin * 60,
	}
}

func (h *OnrampHandler) InitiateB2BOnramp(c *fiber.Ctx) error {
	var req model.OnrampInitRequest
	if err := c.BodyParser(&req); err != nil {
		return model.RespondError(c, fiber.StatusBadRequest,
			model.ErrCodeValidation, "Malformed JSON in request body.")
	}

	if err := h.validateOnrampRequest(&req); err != nil {
		return model.RespondError(c, fiber.StatusUnprocessableEntity,
			model.ErrCodeValidation, err.Error())
	}

	if err := config.ValidatePaymentMethodLimit(req.AmountIdr, req.PaymentMethod, "B2B_WIDGET"); err != nil {
		var lim *config.TransactionLimitError
		if ok := asLimitErr(err, &lim); ok {
			return model.RespondError(c, fiber.StatusUnprocessableEntity,
				model.ErrCodeAmountTooHigh,
				fmt.Sprintf("Amount must be between Rp %.0f and Rp %.0f for %s.",
					lim.Min, lim.Max, req.PaymentMethod))
		}
		return model.RespondError(c, fiber.StatusBadRequest, model.ErrCodeValidation, err.Error())
	}

	host := string(c.Request().Host())
	kycStatus := "UNVERIFIED"
	accountType := "PERSONAL"
	if org := middleware.AuthOrgFromContext(c); org != nil {
		kycStatus = org.KYCStatus
		accountType = org.AccountType
		req.OrganizationID = org.OrganizationID
	}
	tier := revenue.ResolveFeeTier(host, kycStatus, accountType)
	fees := revenue.CalculateDynamicFee(req.AmountIdr, tier)

	resp, err := h.xendit.InitiateOnramp(c.UserContext(), &req, fees, "B2B_WIDGET", h.invoiceExpirySec)
	if err != nil {
		h.logger.Error("onramp initiate failed", "error", err)
		return model.RespondError(c, fiber.StatusInternalServerError,
			model.ErrCodeInternal, "Invoice generation failed.")
	}

	return c.Status(fiber.StatusCreated).JSON(resp)
}

func asLimitErr(err error, target **config.TransactionLimitError) bool {
	if err == nil {
		return false
	}
	if lim, ok := err.(*config.TransactionLimitError); ok {
		*target = lim
		return true
	}
	return false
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

	req.Chain = strings.ToLower(req.Chain)
	req.Token = strings.ToUpper(req.Token)
	return nil
}
