package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/aivo/gateway/internal/cache"
	"github.com/aivo/gateway/internal/config"
	"github.com/aivo/gateway/internal/model"
	"github.com/aivo/gateway/internal/repository"
	"github.com/aivo/gateway/internal/revenue"
	"github.com/shopspring/decimal"
)

const (
	maxInvoicePerHour     = 3
	liveTxStatusKeyPrefix = "live_tx_status:"
	xenditBaseURL         = "https://api.xendit.co"
)

type XenditService struct {
	repo        *repository.TransactionRepo
	offrampRepo *repository.OfframpRepo
	cache       *cache.Cache
	baseURL     string
	secretKey   string
	workerURL   string
	aivoWallet  string
	httpClient  *http.Client
	logger      *slog.Logger
}

func NewXenditService(repo *repository.TransactionRepo, c *cache.Cache, logger *slog.Logger) *XenditService {
	if logger == nil {
		logger = slog.Default()
	}
	return &XenditService{
		repo:       repo,
		cache:      c,
		baseURL:    xenditBaseURL,
		httpClient: &http.Client{Timeout: 15 * time.Second},
		logger:     logger,
	}
}

func (s *XenditService) WithAPIKey(key string) { s.secretKey = key }
func (s *XenditService) WithWorkerURL(url string) { s.workerURL = url }
func (s *XenditService) WithAivoWallet(addr string) { s.aivoWallet = addr }

type xenditInvoiceRequest struct {
	ExternalID       string   `json:"external_id"`
	Amount           float64  `json:"amount"`
	Description      string   `json:"description"`
	InvoiceDuration  int      `json:"invoice_duration"`
	PaymentMethods   []string `json:"payment_methods,omitempty"`
	Currency         string   `json:"currency"`
}

type xenditInvoiceResponse struct {
	ID            string `json:"id"`
	ExternalID    string `json:"external_id"`
	Status        string `json:"status"`
	InvoiceURL    string `json:"invoice_url"`
	QRString      string `json:"qr_string"`
	ExpiryDate    string `json:"expiry_date"`
	BankCode      string `json:"bank_code"`
	AccountNumber string `json:"account_number"`
}

func (s *XenditService) InitiateOnramp(
	ctx context.Context,
	req *model.OnrampInitRequest,
	fees revenue.FeeBreakdown,
	routeType string,
	invoiceDurationSec int,
) (*model.OnrampInitResponse, error) {
	if err := config.ValidatePaymentMethodLimit(req.AmountIdr, req.PaymentMethod, routeType); err != nil {
		return nil, err
	}

	aivoTxID := fmt.Sprintf("tx_aivo_b2b_%d", time.Now().UnixNano()/1e6)
	paymentMethods := []string{req.PaymentMethod}
	if req.PaymentMethod == "QRIS" {
		paymentMethods = []string{"QRIS"}
	}

	inv, err := s.createXenditInvoice(ctx, xenditInvoiceRequest{
		ExternalID:      aivoTxID,
		Amount:          fees.GrossAmountIdr.InexactFloat64(),
		Description:     fmt.Sprintf("AIVO Onramp %s %s", req.Chain, req.Token),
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

	orgID := req.OrganizationID
	var orgPtr *string
	if orgID != "" {
		orgPtr = &orgID
	}

	qrStr := inv.QRString
	vaNum := inv.AccountNumber
	invID := inv.ID
	record := &model.Transaction{
		AivoTxID:          aivoTxID,
		ExternalID:        aivoTxID,
		OrganizationID:    orgPtr,
		GrossAmountIDR:    fees.GrossAmountIdr.StringFixed(2),
		AivoFeeIDR:        fees.AivoRevenueIdr.StringFixed(2),
		NetAmountIDR:      fees.NetAmountIdr.StringFixed(2),
		RouteType:         routeType,
		DestinationWallet: req.WalletAddress,
		Chain:             req.Chain,
		Token:             req.Token,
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

	resp := &model.OnrampInitResponse{
		Status:        "INVOICE_GENERATED",
		TransactionID: aivoTxID,
		PaymentDetails: model.PaymentDetails{
			Method:     req.PaymentMethod,
			QRString:   qrStr,
			InvoiceURL: inv.InvoiceURL,
			VANumber:   vaNum,
			Bank:       inv.BankCode,
			ExpiryAt:   expiry.Unix(),
		},
		Pricing: model.PricingDetails{
			GrossAmountIdr:        fees.GrossAmountIdr.StringFixed(2),
			AivoInfrastructureFee: fees.AivoRevenueIdr.StringFixed(2),
			NetSettlementIdr:      fees.NetAmountIdr.StringFixed(2),
		},
	}
	return resp, nil
}

func (s *XenditService) createXenditInvoice(ctx context.Context, req xenditInvoiceRequest) (*xenditInvoiceResponse, error) {
	if s.secretKey == "" {
		return nil, fmt.Errorf("xendit API key not configured")
	}
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+"/v2/invoices", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Authorization", "Basic "+basicAuth(s.secretKey))
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("xendit returned %d: %s", resp.StatusCode, string(respBody))
	}

	var inv xenditInvoiceResponse
	if err := json.Unmarshal(respBody, &inv); err != nil {
		return nil, fmt.Errorf("decode xendit response: %w", err)
	}
	return &inv, nil
}

func (s *XenditService) CheckInvoiceStatus(ctx context.Context, invoiceID string) (string, error) {
	if invoiceID == "" {
		return "", fmt.Errorf("empty invoice id")
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, s.baseURL+"/v2/invoices/"+invoiceID, nil)
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Authorization", "Basic "+basicAuth(s.secretKey))

	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("xendit returned %d", resp.StatusCode)
	}

	var result struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	return result.Status, nil
}

func (s *XenditService) HandleCallback(ctx context.Context, cb *model.XenditCallback2) (*model.XenditCallbackResponse, error) {
	if s.isOfframpCallback(cb) {
		return s.handleOfframpDisbursementCallback(ctx, cb)
	}

	tx, err := s.repo.GetByExternalID(ctx, cb.ExternalID)
	if err != nil {
		return nil, fmt.Errorf("lookup tx by external_id: %w", err)
	}

	wfID := ""
	if cb.Status == "PAID" || cb.Status == "COMPLETED" || cb.Status == "SETTLED" {
		if err := s.repo.MarkPaid(ctx, tx.AivoTxID); err != nil {
			return nil, fmt.Errorf("mark paid: %w", err)
		}
		_ = s.cache.SetWithTTL(ctx, liveTxStatusKeyPrefix+tx.AivoTxID, string(model.StatusPaid), 86400)

		netAmount, _ := decimal.NewFromString(tx.NetAmountIDR)
		wfID, err = s.triggerDisbursement(ctx, tx, netAmount.InexactFloat64())
		if err != nil {
			s.logger.Error("disbursement enqueue failed", "tx_id", tx.AivoTxID, "error", err)
		}
	}

	return &model.XenditCallbackResponse{
		Received:          true,
		Event:             "CALLBACK_PROCESSED_BY_AIVO_ENGINE",
		DurableWorkflowID: wfID,
	}, nil
}

// TriggerDisbursementForTx enqueues the worker disbursement workflow (exported for cron recovery).
func (s *XenditService) TriggerDisbursementForTx(ctx context.Context, tx *model.Transaction, netAmount float64) (string, error) {
	return s.triggerDisbursement(ctx, tx, netAmount)
}

func (s *XenditService) triggerDisbursement(ctx context.Context, tx *model.Transaction, netAmount float64) (string, error) {
	if s.workerURL == "" {
		return "", nil
	}
	params := model.DisbursementParams{
		TxID:          tx.AivoTxID,
		WalletAddress: tx.DestinationWallet,
		NetAmountIdr:  netAmount,
		TargetChain:   tx.Chain,
		TargetToken:   tx.Token,
		AivoWallet:    s.aivoWallet,
	}
	body, _ := json.Marshal(params)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.workerURL+"/v1/disbursement", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result struct {
		WorkflowID string `json:"workflow_id"`
		Status     string `json:"status"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	if result.WorkflowID != "" {
		_ = s.repo.SetDBOSWorkflowID(ctx, tx.AivoTxID, result.WorkflowID)
	}
	return result.WorkflowID, nil
}

func (s *XenditService) UpdateTxStatusInCache(ctx context.Context, txID string, status model.TransactionStatus) error {
	return s.cache.SetWithTTL(ctx, liveTxStatusKeyPrefix+txID, string(status), 86400)
}

type RateLimitError struct {
	RemainingSeconds int
}

func (e *RateLimitError) Error() string {
	return fmt.Sprintf("rate limit exceeded, retry after %d seconds", e.RemainingSeconds)
}

func basicAuth(key string) string {
	return base64.StdEncoding.EncodeToString([]byte(key + ":"))
}

// generateQRString kept for unit tests (EMVCo-style placeholder when Xendit omits qr_string).
func generateQRString(externalID string, amount decimal.Decimal) string {
	return fmt.Sprintf("00020101021226680014ID1234567890123%020d%s", int(amount.IntPart())*100, externalID)
}
