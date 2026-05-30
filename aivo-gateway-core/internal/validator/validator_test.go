package validator

import (
	"testing"
)

func TestWalletValidationRules(t *testing.T) {
	InitCustomRules()

	type testCase struct {
		name    string
		address string
		rule    string
		valid   bool
	}

	tests := []testCase{
		// EVM — Valid
		{name: "EVM Valid - Standard Base address", address: "0x71C7656EC7ab88b098defB751B7401B5f6d1476B", rule: "evm_wallet", valid: true},
		{name: "EVM Valid - All zeros", address: "0x0000000000000000000000000000000000000000", rule: "evm_wallet", valid: true},
		{name: "EVM Valid - Random valid", address: "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266", rule: "evm_wallet", valid: true},
		// EVM — Invalid
		{name: "EVM Invalid - Too short", address: "0x71C7656EC7ab88b098defB751B7401B", rule: "evm_wallet", valid: false},
		{name: "EVM Invalid - Non-hex char G", address: "0x71C7656EC7ab88b098defB751B7401B5f6d1476GG", rule: "evm_wallet", valid: false},
		{name: "EVM Invalid - Missing 0x prefix", address: "71C7656EC7ab88b098defB751B7401B5f6d1476B", rule: "evm_wallet", valid: false},
		{name: "EVM Invalid - Lowercase only also valid", address: "0xabcdef1234567890abcdef1234567890abcdef12", rule: "evm_wallet", valid: true},
		// Solana — Valid
		{name: "Solana Valid - 44 chars Base58", address: "Hn7cABviFrJePZg63CBi1jFaJGgg6XW151761563", rule: "solana_wallet", valid: true},
		{name: "Solana Valid - 32 chars", address: "3M5KHKJ9wNbq3TkMEtmSxS9mR3TL3rX3c", rule: "solana_wallet", valid: true},
		{name: "Solana Valid - 44 chars", address: "3M5KHKJ9wNbq3TkMEtmSxS9mR3TL3rX3c3r", rule: "solana_wallet", valid: true},
		// Solana — Invalid
		{name: "Solana Invalid - Contains 0 (not in Base58 alphabet)", address: "HN7cABviFrJePZg63CBi1jFaJGgg6XW151761560", rule: "solana_wallet", valid: false},
		{name: "Solana Invalid - Too short (31 chars)", address: "Hn7cABviFrJePZg63CBi1jFaJGgg6X", rule: "solana_wallet", valid: false},
		{name: "Solana Invalid - Too long (45 chars)", address: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", rule: "solana_wallet", valid: false},
		{name: "Solana Invalid - Contains I O l (not in Base58 alphabet)", address: "Il1IllIllIllIllIllIllIllIllIllIllIllI", rule: "solana_wallet", valid: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate.Var(tt.address, tt.rule)
			isValid := err == nil
			if isValid != tt.valid {
				t.Errorf("address=%q rule=%q: got valid=%v, want %v. err=%v",
					tt.address, tt.rule, isValid, tt.valid, err)
			}
		})
	}
}

func TestValidateStructReturnsNilOnValidInput(t *testing.T) {
	InitCustomRules()
	type T struct {
		Wallet string `validate:"required,evm_wallet"`
	}
	errs := ValidateStruct(&T{Wallet: "0x71C7656EC7ab88b098defB751B7401B5f6d1476B"})
	if errs != nil {
		t.Errorf("expected nil for valid struct, got %v", errs)
	}
}

func TestValidateStructReturnsErrorsOnInvalidInput(t *testing.T) {
	InitCustomRules()
	type T struct {
		Wallet string `validate:"required,evm_wallet"`
	}
	errs := ValidateStruct(&T{Wallet: "invalid"})
	if len(errs) == 0 {
		t.Errorf("expected validation errors for invalid wallet, got nil")
	}
}

func TestValidateStructEmptyInput(t *testing.T) {
	InitCustomRules()
	// Validating nil or empty struct with no required fields should return nil
	type T struct {
		Note string `validate:"omitempty"`
	}
	errs := ValidateStruct(&T{Note: ""})
	if errs != nil {
		t.Errorf("expected nil for empty struct, got %v", errs)
	}
}

type validStruct struct {
	Amount float64 `validate:"required,gt=9999"`
	Wallet string  `validate:"required,evm_wallet"`
	Chain  string  `validate:"required,oneof=base solana polygon"`
}

func TestStructValidation(t *testing.T) {
	InitCustomRules()

	tests := []struct {
		name    string
		args    validStruct
		wantErr bool
	}{
		{
			name:    "Valid - 150000 IDR + valid EVM wallet + base chain",
			args:    validStruct{Amount: 150000, Wallet: "0x71C7656EC7ab88b098defB751B7401B5f6d1476B", Chain: "base"},
			wantErr: false,
		},
		{
			name:    "Valid - minimum 10000 + valid EVM + solana",
			args:    validStruct{Amount: 10000, Wallet: "0x71C7656EC7ab88b098defB751B7401B5f6d1476B", Chain: "solana"},
			wantErr: false,
		},
		{
			name:    "Invalid - Amount below minimum (9999)",
			args:    validStruct{Amount: 5000, Wallet: "0x71C7656EC7ab88b098defB751B7401B5f6d1476B", Chain: "base"},
			wantErr: true,
		},
		{
			name:    "Invalid - Invalid EVM wallet",
			args:    validStruct{Amount: 150000, Wallet: "0xInvalid", Chain: "base"},
			wantErr: true,
		},
		{
			name:    "Invalid - Chain not in allowed list",
			args:    validStruct{Amount: 150000, Wallet: "0x71C7656EC7ab88b098defB751B7401B5f6d1476B", Chain: "ethereum"},
			wantErr: true,
		},
		{
			name:    "Invalid - Missing wallet",
			args:    validStruct{Amount: 150000, Chain: "base"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate.Struct(tt.args)
			hasErr := err != nil
			if hasErr != tt.wantErr {
				t.Errorf("got err=%v, want err=%v", hasErr, tt.wantErr)
			}
		})
	}
}
