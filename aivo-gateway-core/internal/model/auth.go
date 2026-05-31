package model

// AuthenticatedOrg is set on Fiber context after API key validation.
type AuthenticatedOrg struct {
	APIKeyID         string
	OrganizationID   string
	OrganizationName string
	Tier             string // PERSONAL | CORPORATE (legacy tier column)
	KYCStatus        string // UNVERIFIED | PENDING_REVIEW | APPROVED | REJECTED
	AccountType      string // PERSONAL | INSTITUTION
	KeyType          string
}
