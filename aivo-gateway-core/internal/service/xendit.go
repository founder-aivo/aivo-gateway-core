package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/aivo/gateway/internal/cache"
	"github.com/aivo/gateway/internal/model"
	"github.com/aivo/gateway/internal/repository"
	"github.com/shopspring/decimal"
)

const (
	maxInvoicePerHour    = 3
	invoiceExpirySecs    = 900
	liveTxStatusKeyPrefix = "live_tx_status:"
	xenditBaseURL        = "https://api.xendit.co"
)

type XenditService struct {
	repo       *repository.TransactionRepo
	cache      *cache.Cache
	baseURL    string
	secretKey  string
	httpClient *http.Client
}

func NewXenditService(repo *repository.TransactionRepo, cache *cache.Cache) *XenditService {
	return &XenditService{
		repo:       repo,
		cache:      cache,
		baseURL:    xenditBaseURL,
		secretKey:  "", // loaded from config via WithAPIKey
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

// WithAPIKey sets the Xendit API key (called after config load in main).
func (s *XenditService) WithAPIKey(key string) {
	s.secretKey = key
}

func basicAuth(key string) string {
	return base64.StdEncoding.EncodeToString([]byte(key + ":"))
}

func (s *XenditService) CheckRateLimit(ctx context.Context, ipOrWallet string) (bool, int, error) {
	key := "rate:" + ipOrWallet
	count, err := s.cache.IncrementRateLimit(ctx, key)
	if err != nil {
		return false, 0, fmt.Errorf("rate limit incr: %w", err)
	}
	if count == 1 {
		_ = s.cache.SetWithTTL(ctx, key, "1", 3600)
	}
	remaining := maxInvoicePerHour - int(count)
	if remaining < 0 {
		remaining = 0
	}
	return count <= maxInvoicePerHour, remaining, nil
}

func (s *XenditService) CreateInvoice(ctx context.Context, req *model.OnrampInitRequest, grossAmount decimal.Decimal, feeAmount decimal.Decimal, netAmount decimal.Decimal) (*model.OnrampInitResponse, error) {
	ip := ctx.Value("client_ip").(string)

	allowed, remaining, err := s.CheckRateLimit(ctx, ip)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, &RateLimitError{RemainingSeconds: remaining}
	}

	externalID := fmt.Sprintf("tx_aivo_b2b_%d", time.Now().UnixNano()/1e6)

	resp := &model.OnrampInitResponse{
		Status:        "INVOICE_GENERATED",
		TransactionID: externalID,
		PaymentDetails: model.PaymentDetails{
			Method:   req.PaymentMethod,
			ExpiryAt: int64(invoiceExpirySecs),
		},
		Pricing: model.PricingDetails{
			GrossAmountIdr:        grossAmount.StringFixed(2),
			AivoInfrastructureFee: feeAmount.StringFixed(2),
			NetSettlementIdr:     netAmount.StringFixed(2),
		},
	}

	if req.PaymentMethod == "QRIS" {
		resp.PaymentDetails.QRString = generateQRString(externalID, netAmount)
	}

	cacheKey := liveTxStatusKeyPrefix + externalID
	_ = s.cache.SetWithTTL(ctx, cacheKey, string(model.StatusPendingPayment), invoiceExpirySecs)

	return resp, nil
}

func (s *XenditService) UpdateTxStatusInCache(ctx context.Context, txID string, status model.TransactionStatus) error {
	cacheKey := liveTxStatusKeyPrefix + txID
	return s.cache.SetWithTTL(ctx, cacheKey, string(status), 86400)
}

func (s *XenditService) GetTxStatusFromCache(ctx context.Context, txID string) (string, error) {
	return s.cache.Get(ctx, liveTxStatusKeyPrefix+txID)
}

// CheckInvoiceStatus fetches the current status of an invoice from Xendit.
func (s *XenditService) CheckInvoiceStatus(ctx context.Context, invoiceID string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", s.baseURL+"/v2/invoices/"+invoiceID, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Basic "+basicAuth(s.secretKey))

	resp, err := s.httpClient.Do(req)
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
	tx, err := s.repo.GetByXenditExternalID(ctx, cb.ExternalID)
	if err != nil {
		return nil, fmt.Errorf("lookup tx by external_id: %w", err)
	}

	if cb.Status == "PAID" || cb.Status == "COMPLETED" {
		_ = s.repo.MarkPaid(ctx, tx.AivoTxID)
		_ = s.UpdateTxStatusInCache(ctx, tx.AivoTxID, model.StatusPaidAwaitingDispense)
		_ = s.UpdateTxStatusInCache(ctx, tx.XenditExternalID, model.StatusPaidAwaitingDispense)
	}

	wfID := fmt.Sprintf("wf_aivo_%s_active", tx.AivoTxID)
	return &model.XenditCallbackResponse{
		Received:          true,
		Event:             "CALLBACK_PROCESSED_BY_AIVO_ENGINE",
		DurableWorkflowID: wfID,
	}, nil
}

type RateLimitError struct {
	RemainingSeconds int
}

func (e *RateLimitError) Error() string {
	return fmt.Sprintf("rate limit exceeded, retry after %d seconds", e.RemainingSeconds)
}

func generateQRString(externalID string, amount decimal.Decimal) string {
	return fmt.Sprintf("00020101021226680014ID1234567890123%020d%s", int(amount.IntPart())*100, externalID)
}