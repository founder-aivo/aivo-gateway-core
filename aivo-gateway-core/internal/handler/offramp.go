package handler

import (
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/aivo/gateway/internal/config"
	"github.com/aivo/gateway/internal/middleware"
	"github.com/aivo/gateway/internal/model"
	"github.com/aivo/gateway/internal/repository"
	"github.com/aivo/gateway/internal/revenue"
	"github.com/aivo/gateway/internal/service"
	"github.com/aivo/gateway/internal/web3"
	"github.com/gofiber/fiber/v2"
)

type OfframpHandler struct {
	bankRepo    *repository.BankAccountRepo
	offrampRepo *repository.OfframpRepo
	xendit      *service.XenditService
	txVerify    *web3.OfframpTxVerifier
	logger      *slog.Logger
}

func NewOfframpHandler(
	bankRepo *repository.BankAccountRepo,
	offrampRepo *repository.OfframpRepo,
	xendit *service.XenditService,
	txVerify *web3.OfframpTxVerifier,
	logger *slog.Logger,
) *OfframpHandler {
	return &OfframpHandler{
		bankRepo:    bankRepo,
		offrampRepo: offrampRepo,
		xendit:      xendit,
		txVerify:    txVerify,
		logger:      logger,
	}
}

func (h *OfframpHandler) RegisterBankAccount(c *fiber.Ctx) error {
	org := middleware.AuthOrgFromContext(c)
	if org == nil {
		return model.RespondError(c, fiber.StatusUnauthorized,
			model.ErrCodeUnauthorized, "Authentication required.")
	}

	var req model.RegisterBankAccountRequest
	if err := c.BodyParser(&req); err != nil {
		return model.RespondError(c, fiber.StatusBadRequest,
			model.ErrCodeMalformed, "Malformed JSON in request body.")
	}
	if req.BankCode == "" || req.AccountNumber == "" || req.AccountName == "" {
		return model.RespondError(c, fiber.StatusUnprocessableEntity,
			model.ErrCodeValidation, "bank_code, account_number, and account_name are required.")
	}

	acct := &model.BankAccount{
		OrganizationID: org.OrganizationID,
		BankCode:       req.BankCode,
		AccountNumber:  req.AccountNumber,
		AccountName:    req.AccountName,
	}
	if err := h.bankRepo.Create(c.UserContext(), acct); err != nil {
		h.logger.Error("register bank account failed", "error", err)
		return model.RespondError(c, fiber.StatusInternalServerError,
			model.ErrCodeInternal, "Could not register bank account.")
	}

	return c.Status(fiber.StatusCreated).JSON(acct)
}

func (h *OfframpHandler) ListBankAccounts(c *fiber.Ctx) error {
	org := middleware.AuthOrgFromContext(c)
	if org == nil {
		return model.RespondError(c, fiber.StatusUnauthorized,
			model.ErrCodeUnauthorized, "Authentication required.")
	}
	list, err := h.bankRepo.ListByOrganization(c.UserContext(), org.OrganizationID)
	if err != nil {
		return model.RespondError(c, fiber.StatusInternalServerError,
			model.ErrCodeInternal, "Could not list bank accounts.")
	}
	if list == nil {
		list = []model.BankAccount{}
	}
	return c.JSON(fiber.Map{"accounts": list})
}

func (h *OfframpHandler) InitiateOfframp(c *fiber.Ctx) error {
	org := middleware.AuthOrgFromContext(c)
	if org == nil {
		return model.RespondError(c, fiber.StatusUnauthorized,
			model.ErrCodeUnauthorized, "Authentication required.")
	}

	var req model.OfframpInitiateRequest
	if err := c.BodyParser(&req); err != nil {
		return model.RespondError(c, fiber.StatusBadRequest,
			model.ErrCodeMalformed, "Malformed JSON in request body.")
	}
	if req.BankAccountID == "" || req.AmountIdr <= 0 || req.TxHash == "" {
		return model.RespondError(c, fiber.StatusUnprocessableEntity,
			model.ErrCodeValidation, "bank_account_id, amount_idr, and tx_hash are required.")
	}

	if err := config.ValidateB2BQRISAmount(req.AmountIdr); err != nil {
		return model.RespondError(c, fiber.StatusUnprocessableEntity,
			model.ErrCodeAmountTooHigh, "Off-ramp amount exceeds allowed limits.")
	}

	ctx := c.UserContext()
	if existing, err := h.offrampRepo.GetBySourceTxHash(ctx, req.TxHash); err == nil && existing != nil {
		return model.RespondError(c, fiber.StatusConflict,
			model.ErrCodeValidation, "This on-chain transaction was already used for off-ramp.")
	}

	bank, err := h.bankRepo.GetByID(ctx, org.OrganizationID, req.BankAccountID)
	if err != nil {
		return model.RespondError(c, fiber.StatusNotFound,
			model.ErrCodeValidation, "Bank account not found for this organization.")
	}

	if req.SourceChain == "" {
		req.SourceChain = "base"
	}
	if req.SourceToken == "" {
		req.SourceToken = "USDC"
	}

	if h.txVerify != nil {
		if err := h.txVerify.VerifyDeposit(ctx, web3.OfframpVerifyInput{
			TxHash:         req.TxHash,
			Chain:          req.SourceChain,
			Token:          req.SourceToken,
			GrossAmountIdr: req.AmountIdr,
		}); err != nil {
			h.logger.Warn("offramp on-chain verification failed",
				"tx_hash", req.TxHash,
				"chain", req.SourceChain,
				"error", err,
			)
			return model.RespondError(c, fiber.StatusUnprocessableEntity,
				model.ErrCodeOnChainVerify, "On-chain deposit could not be verified: "+err.Error())
		}
	}

	host := string(c.Request().Host())
	tier := revenue.ResolveFeeTier(host, org.KYCStatus, org.AccountType)
	fees := revenue.CalculateDynamicFee(req.AmountIdr, tier)

	aivoPayoutID := fmt.Sprintf("payout_aivo_%d", time.Now().UnixNano()/1e6)

	disburse, err := h.xendit.CreateDisbursement(
		ctx,
		aivoPayoutID,
		bank,
		fees.NetAmountIdr.InexactFloat64(),
		fmt.Sprintf("AIVO Off-ramp %s %s", strings.ToUpper(req.SourceChain), req.SourceToken),
	)
	if err != nil {
		h.logger.Error("xendit disbursement failed", "error", err, "payout_id", aivoPayoutID)
		return model.RespondError(c, fiber.StatusInternalServerError,
			model.ErrCodeInternal, "Fiat disbursement submission failed.")
	}

	xenditID := disburse.ID
	record := &model.OfframpPayout{
		OrganizationID: org.OrganizationID,
		BankAccountID:  req.BankAccountID,
		AivoPayoutID:   aivoPayoutID,
		XenditDisburseID: &xenditID,
		SourceTxHash:   req.TxHash,
		SourceChain:    strings.ToLower(req.SourceChain),
		SourceToken:    strings.ToUpper(req.SourceToken),
		GrossAmountIDR: fees.GrossAmountIdr.StringFixed(2),
		AivoFeeIDR:     fees.AivoRevenueIdr.StringFixed(2),
		NetAmountIDR:   fees.NetAmountIdr.StringFixed(2),
		Status:         "DISBURSING",
	}
	if err := h.offrampRepo.Create(ctx, record); err != nil {
		h.logger.Error("persist offramp payout failed", "error", err)
	}

	return c.Status(fiber.StatusAccepted).JSON(model.OfframpInitiateResponse{
		Status:           "DISBURSING",
		AivoPayoutID:     aivoPayoutID,
		XenditDisburseID: disburse.ID,
		NetAmountIdr:     fees.NetAmountIdr.StringFixed(2),
		SourceTxHash:     req.TxHash,
	})
}

// GetPayoutStatus returns off-ramp payout status from Postgres.
// GET /v1/offramp/payouts/:aivo_payout_id/status
func (h *OfframpHandler) GetPayoutStatus(c *fiber.Ctx) error {
	org := middleware.AuthOrgFromContext(c)
	if org == nil {
		return model.RespondError(c, fiber.StatusUnauthorized,
			model.ErrCodeUnauthorized, "Authentication required.")
	}

	payoutID := c.Params("aivo_payout_id")
	if payoutID == "" {
		return model.RespondError(c, fiber.StatusBadRequest,
			model.ErrCodeValidation, "aivo_payout_id is required.")
	}

	payout, err := h.offrampRepo.GetByAivoPayoutID(c.UserContext(), payoutID)
	if err != nil {
		if repository.IsOfframpNotFound(err) {
			return model.RespondError(c, fiber.StatusNotFound,
				model.ErrCodeValidation, "Payout not found.")
		}
		return model.RespondError(c, fiber.StatusInternalServerError,
			model.ErrCodeInternal, "Could not load payout status.")
	}
	if payout.OrganizationID != org.OrganizationID {
		return model.RespondError(c, fiber.StatusNotFound,
			model.ErrCodeValidation, "Payout not found.")
	}

	resp := fiber.Map{
		"aivo_payout_id": payout.AivoPayoutID,
		"status":         payout.Status,
		"source_tx_hash": payout.SourceTxHash,
		"net_amount_idr": payout.NetAmountIDR,
	}
	if payout.XenditDisburseID != nil {
		resp["xendit_disburse_id"] = *payout.XenditDisburseID
	}
	if payout.CompletedAt != nil {
		resp["completed_at"] = payout.CompletedAt.Unix()
	}
	return c.JSON(resp)
}
