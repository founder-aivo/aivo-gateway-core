package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/aivo/gateway/internal/model"
)

type xenditDisburseRequest struct {
	ExternalID        string `json:"external_id"`
	BankCode          string `json:"bank_code"`
	AccountHolderName string `json:"account_holder_name"`
	AccountNumber     string `json:"account_number"`
	Description       string `json:"description"`
	Amount            int64  `json:"amount"`
}

type xenditDisburseResponse struct {
	ID         string `json:"id"`
	ExternalID string `json:"external_id"`
	Status     string `json:"status"`
}

// CreateDisbursement submits an IDR bank transfer via Xendit Disbursements API.
func (s *XenditService) CreateDisbursement(
	ctx context.Context,
	externalID string,
	bank *model.BankAccount,
	netAmountIdr float64,
	description string,
) (*xenditDisburseResponse, error) {
	if s.secretKey == "" {
		return nil, fmt.Errorf("xendit API key not configured")
	}
	payload := xenditDisburseRequest{
		ExternalID:        externalID,
		BankCode:          bank.BankCode,
		AccountHolderName: bank.AccountName,
		AccountNumber:     bank.AccountNumber,
		Description:       description,
		Amount:            int64(netAmountIdr),
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+"/disbursements", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Authorization", "Basic "+basicAuth(s.secretKey))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Idempotency-key", externalID)

	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("xendit disbursement returned %d: %s", resp.StatusCode, string(respBody))
	}

	var out xenditDisburseResponse
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, fmt.Errorf("decode disbursement: %w", err)
	}
	return &out, nil
}
