package middleware

import (
	"github.com/aivo/gateway/internal/model"
	"github.com/aivo/gateway/internal/repository"
	"github.com/gofiber/fiber/v2"
)

// Offramp tier limits per blueprint (registered bank accounts).
const (
	offrampLimitFree      = 1
	offrampLimitPersonal  = 5
	offrampLimitCorporate = 1_000_000 // practical uncapped guard
)

// OfframpTierGuard blocks bank account registration when org exceeds tier cap.
func OfframpTierGuard(bankRepo *repository.BankAccountRepo) fiber.Handler {
	return func(c *fiber.Ctx) error {
		org := AuthOrgFromContext(c)
		if org == nil {
			return model.RespondError(c, fiber.StatusUnauthorized,
				model.ErrCodeUnauthorized, "Authentication required.")
		}

		count, err := bankRepo.CountByOrganization(c.UserContext(), org.OrganizationID)
		if err != nil {
			return model.RespondError(c, fiber.StatusInternalServerError,
				model.ErrCodeInternal, "Could not verify bank account limit.")
		}

		limit := offrampLimitForOrg(org)
		if count >= limit {
			return model.RespondError(c, fiber.StatusForbidden,
				"AIVO_TIER_BANK_LIMIT_EXCEEDED",
				"Bank account limit reached for your tier. Complete KYC to increase limits.")
		}
		return c.Next()
	}
}

func offrampLimitForOrg(org *model.AuthenticatedOrg) int {
	if org.KYCStatus != "APPROVED" {
		return offrampLimitFree
	}
	if org.AccountType == "INSTITUTION" || org.Tier == "CORPORATE" {
		return offrampLimitCorporate
	}
	return offrampLimitPersonal
}
