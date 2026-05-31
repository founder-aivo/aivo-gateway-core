package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/aivo/gateway/internal/model"
)

// CheckDisbursementStatus polls Xendit for a disbursement by ID.
func (s *XenditService) CheckDisbursementStatus(ctx context.Context, disbursementID string) (string, error) {
	if disbursementID == "" {
		return "", fmt.Errorf("empty disbursement id")
	}
	if s.secretKey == "" {
		return "", fmt.Errorf("xendit API key not configured")
	}

	httpReq, err := http.NewRequestWithContext(
		ctx, http.MethodGet, s.baseURL+"/disbursements/"+disbursementID, nil,
	)
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Authorization", "Basic "+basicAuth(s.secretKey))

	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("xendit disbursement status returned %d: %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("decode disbursement status: %w", err)
	}
	return result.Status, nil
}

// ApplyOfframpDisbursementStatus updates ledger from a Xendit disbursement status string.
func (s *XenditService) ApplyOfframpDisbursementStatus(ctx context.Context, aivoPayoutID, xenditStatus string) error {
	_, err := s.handleOfframpDisbursementCallback(ctx, &model.XenditCallback2{
		ExternalID: aivoPayoutID,
		Status:     xenditStatus,
	})
	return err
}
