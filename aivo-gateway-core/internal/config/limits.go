package config

import (
	"errors"
)

// TransactionLimitError is returned when a transaction amount exceeds allowed bounds.
type TransactionLimitError struct {
	Field    string
	Min      float64
	Max      float64
	Received float64
}

func (e *TransactionLimitError) Error() string {
	return "transaction amount out of bounds"
}

// ValidateSwapAmount checks B2C swap route limits by payment method.
// QRIS: Rp 10,000 – Rp 5,000,000 (Xendit hard cap). VA: up to Rp 5,000,000,000.
func ValidateSwapAmount(amount float64, method string) error {
	if amount < 10000 {
		return &TransactionLimitError{Field: "fiat_amount", Min: 10000, Max: 0, Received: amount}
	}
	switch method {
	case "QRIS":
		if amount > 5000000 {
			return &TransactionLimitError{Field: "fiat_amount", Min: 10000, Max: 5000000, Received: amount}
		}
	case "BCA", "MANDIRI", "BRI", "BNI":
		if amount > 5000000000 {
			return &TransactionLimitError{Field: "fiat_amount", Min: 10000, Max: 5000000000, Received: amount}
		}
	default:
		return errors.New("unknown payment method: " + method)
	}
	return nil
}

// ValidateB2BQRISAmount checks B2B QRIS limits (Rp 10,000 - Rp 5,000,000).
func ValidateB2BQRISAmount(amount float64) error {
	if amount < 10000 || amount > 5000000 {
		return &TransactionLimitError{Field: "amount_idr", Min: 10000, Max: 5000000, Received: amount}
	}
	return nil
}

// ValidateB2BVAAmount checks B2B VA limits (Rp 10,000 - Rp 5,000,000,000).
func ValidateB2BVAAmount(amount float64) error {
	if amount < 10000 || amount > 5000000000 {
		return &TransactionLimitError{Field: "amount_idr", Min: 10000, Max: 5000000000, Received: amount}
	}
	return nil
}

// ValidatePaymentMethodLimit applies the correct limit based on payment method.
func ValidatePaymentMethodLimit(amount float64, method, route string) error {
	if route == "B2C_SWAP" {
		return ValidateSwapAmount(amount, method)
	}
	switch method {
	case "QRIS":
		return ValidateB2BQRISAmount(amount)
	case "BCA", "MANDIRI", "BRI", "BNI":
		return ValidateB2BVAAmount(amount)
	}
	return errors.New("unknown payment method: " + method)
}
