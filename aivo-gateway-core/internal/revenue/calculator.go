package revenue

import (
	"strings"

	"github.com/shopspring/decimal"
)

// FeeBreakdown holds the result of a fee calculation.
// All monetary values use arbitrary-precision decimal to avoid floating-point errors.
type FeeBreakdown struct {
	GrossAmountIdr decimal.Decimal // Total fiat payload (gross)
	AivoRevenueIdr decimal.Decimal // Platform take-rate fee
	NetAmountIdr   decimal.Decimal // Residual for crypto conversion
}

// CalculateFee applies fixed monetization parameters.
// isSwapSubdomain = true  → B2C Swap Route (2.0% flat)
// isSwapSubdomain = false → B2B App Route  (1.0% flat)
func CalculateFee(amountIdr float64, isSwapSubdomain bool) FeeBreakdown {
	gross := decimal.NewFromFloat(amountIdr)

	var feeRate decimal.Decimal
	if isSwapSubdomain {
		feeRate = decimal.NewFromFloat(0.02) // 2.0% Flat Swap Fee
	} else {
		feeRate = decimal.NewFromFloat(0.01) // 1.0% Flat B2B App Fee
	}

	aivoFee := gross.Mul(feeRate).Round(2)
	netAmount := gross.Sub(aivoFee)

	return FeeBreakdown{
		GrossAmountIdr: gross,
		AivoRevenueIdr: aivoFee,
		NetAmountIdr:   netAmount,
	}
}

// Tier constants for dynamic fee calculation
const (
	TierPersonal  = "PERSONAL"
	TierCorporate = "CORPORATE"
	TierNonKYC    = "NON_KYC"
)

// feeRates maps tier to platform fee rate
var feeRates = map[string]decimal.Decimal{
	TierPersonal:  decimal.NewFromFloat(0.015), // 1.5% Personal KYC
	TierCorporate: decimal.NewFromFloat(0.01),  // 1.0% Corporate KYC
	TierNonKYC:    decimal.NewFromFloat(0.02),  // 2.0% Non-KYC
}

// CalculateDynamicFee applies tiered fee structure for KYC-aware routes.
func CalculateDynamicFee(amountIdr float64, tier string) FeeBreakdown {
	gross := decimal.NewFromFloat(amountIdr)

	rate, ok := feeRates[tier]
	if !ok {
		rate = feeRates[TierNonKYC]
	}

	aivoFee := gross.Mul(rate).Round(2)
	netAmount := gross.Sub(aivoFee)

	return FeeBreakdown{
		GrossAmountIdr: gross,
		AivoRevenueIdr: aivoFee,
		NetAmountIdr:   netAmount,
	}
}

// ResolveFeeTier maps host + KYC context to a fee tier constant.
func ResolveFeeTier(host, kycStatus, accountType string) string {
	host = strings.ToLower(host)
	if strings.HasPrefix(host, "swap.") || kycStatus == "" || kycStatus == "UNVERIFIED" {
		return TierNonKYC
	}
	if kycStatus == "APPROVED" && accountType == "INSTITUTION" {
		return TierCorporate
	}
	if kycStatus == "APPROVED" {
		return TierPersonal
	}
	return TierNonKYC
}