package validator

import (
	"regexp"

	"github.com/go-playground/validator/v10"
)

var Validate = validator.New()

// InitCustomRules registers blockchain wallet format rules.
// EVM wallets: 0x prefix + exactly 40 hex characters (total 42 chars).
// Solana wallets: Base58, 32-44 characters.
func InitCustomRules() {
	_ = Validate.RegisterValidation("evm_wallet", func(fl validator.FieldLevel) bool {
		addr := fl.Field().String()
		matched, _ := regexp.MatchString(`^0x[0-9a-fA-F]{40}$`, addr)
		return matched
	})
	_ = Validate.RegisterValidation("solana_wallet", func(fl validator.FieldLevel) bool {
		addr := fl.Field().String()
		matched, _ := regexp.MatchString(`^[1-9A-HJ-NP-Za-km-z]{32,44}$`, addr)
		return matched
	})
}

// ValidationErrorResponse maps field-level validation failures to API error format.
type ValidationErrorResponse struct {
	Field string `json:"field"`
	Tag   string `json:"tag"`
	Value string `json:"value,omitempty"`
}

// ValidateStruct validates a struct and returns structured validation errors.
// This is the pure validation function — used in unit tests.
func ValidateStruct(schema interface{}) []*ValidationErrorResponse {
	var errs []*ValidationErrorResponse
	if err := Validate.Struct(schema); err != nil {
		for _, err := range err.(validator.ValidationErrors) {
			errs = append(errs, &ValidationErrorResponse{
				Field: err.Field(),
				Tag:   err.Tag(),
				Value: err.Param(),
			})
		}
	}
	return errs
}
