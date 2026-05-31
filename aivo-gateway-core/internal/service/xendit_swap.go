package service

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/aivo/gateway/internal/config"
	"github.com/aivo/gateway/internal/model"
	"github.com/aivo/gateway/internal/revenue"
)

// InitiateSwap creates a B2C retail swap invoice (swap.aivo.sh route).
func (s *XenditService) InitiateSwap(
	ctx context.Context,
	req *model.SwapExecuteRequest2,
	fees revenue.FeeBreakdown,
	invoiceDurationSec int,
) (*model.SwapExecuteResponse2, error) {
	if err := config.ValidatePaymentMethodLimit(req.FiatAmount, req.PaymentMethod, "B2C_SWAP"); err != nil {
		return nil, err
	}

	aivoTxID := fmt.Sprintf("tx_aivo_swap_%d", time.Now().UnixNano()/1e6)
	paymentMethods := []string{req.PaymentMethod}
	if req.PaymentMethod == "QRIS" {
		paymentMethods = []string{"QRIS"}
	}

	inv, err := s.createXenditInvoice(ctx, xenditInvoiceRequest{
		ExternalID:      aivoTxID,
		Amount:          fees.GrossAmountIdr.InexactFloat64(),
		Description:     fmt.Sprintf("AIVO Swap %s %s", req.TargetChain, req.TargetToken),
		InvoiceDuration: invoiceDurationSec,
		PaymentMethods:  paymentMethods,
		Currency:        "IDR",
	})
	if err != nil {
		return nil, fmt.Errorf("xendit create invoice: %w", err)
	}

	var expiry time.Time
	if inv.ExpiryDate != "" {
		expiry, _ = time.Parse(time.RFC3339, inv.ExpiryDate)
	}
	if expiry.IsZero() {
		expiry = time.Now().Add(time.Duration(invoiceDurationSec) * time.Second)
	}

	qrStr := inv.QRString
	vaNum := inv.AccountNumber
	invID := inv.ID
	record := &model.Transaction{
		AivoTxID:          aivoTxID,
		ExternalID:        aivoTxID,
		GrossAmountIDR:    fees.GrossAmountIdr.StringFixed(2),
		AivoFeeIDR:        fees.AivoRevenueIdr.StringFixed(2),
		NetAmountIDR:      fees.NetAmountIdr.StringFixed(2),
		RouteType:         "B2C_SWAP",
		DestinationWallet: req.DestinationWallet,
		Chain:             req.TargetChain,
		Token:             req.TargetToken,
		PaymentMethod:     req.PaymentMethod,
		XenditInvoiceID:   &invID,
		Status:            model.StatusPendingPayment,
	}
	if qrStr != "" {
		record.XenditQRString = &qrStr
	}
	if vaNum != "" {
		record.XenditVANumber = &vaNum
	}
	record.XenditExpiry = &expiry

	if err := s.repo.Create(ctx, record); err != nil {
		return nil, fmt.Errorf("persist transaction: %w", err)
	}

	_ = s.cache.SetWithTTL(ctx, liveTxStatusKeyPrefix+aivoTxID, string(model.StatusPendingPayment), invoiceDurationSec)

	estCrypto := fees.NetAmountIdr.InexactFloat64() / 16000
	estStr := fmt.Sprintf("%.6f", math.Round(estCrypto*1e6)/1e6)

	method := req.PaymentMethod
	if vaNum != "" && method != "QRIS" {
		method = "VIRTUAL_ACCOUNT"
	}

	return &model.SwapExecuteResponse2{
		Status: "INVOICE_GENERATED",
		SwapID: aivoTxID,
		PaymentDetails: model.SwapPaymentDetails{
			Method:   method,
			QRString: qrStr,
			Bank:     inv.BankCode,
			VANumber: vaNum,
			ExpiryAt: expiry.Unix(),
		},
		Pricing: model.SwapPricing{
			GrossAmountIdr:           fees.GrossAmountIdr.StringFixed(2),
			AivoInfrastructureFeeIdr: fees.AivoRevenueIdr.StringFixed(2),
			NetSettlementIdr:         fees.NetAmountIdr.StringFixed(2),
			EstimatedCrypto:          estStr,
		},
	}, nil
}
