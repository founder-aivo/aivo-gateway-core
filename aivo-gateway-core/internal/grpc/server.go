package grpc

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/aivo/gateway/internal/model"
	"github.com/aivo/gateway/internal/repository"
	"github.com/aivo/gateway/internal/revenue"
	"github.com/aivo/gateway/internal/service"
	gatewayv1 "github.com/aivo/gateway/proto/gateway/v1"
)

// Server implements AivoInternalService (admin / investor / app.aivo.sh private RPC).
type Server struct {
	gatewayv1.UnimplementedAivoInternalServiceServer
	stats    *repository.StatsRepo
	orgRepo  *repository.OrganizationRepo
	txRepo   *repository.TransactionRepo
	xendit   *service.XenditService
	investor string
	logger   *slog.Logger
}

func NewServer(
	stats *repository.StatsRepo,
	org *repository.OrganizationRepo,
	tx *repository.TransactionRepo,
	xendit *service.XenditService,
	investorToken string,
	logger *slog.Logger,
) *Server {
	return &Server{
		stats:    stats,
		orgRepo:  org,
		txRepo:   tx,
		xendit:   xendit,
		investor: investorToken,
		logger:   logger,
	}
}

func (s *Server) GetDeveloperStats(ctx context.Context, req *gatewayv1.GetDeveloperStatsRequest) (*gatewayv1.GetDeveloperStatsResponse, error) {
	if req.OrganizationID == "" {
		return nil, fmt.Errorf("organization_id required")
	}
	st, err := s.stats.GetOrgStats(ctx, req.OrganizationID)
	if err != nil {
		return nil, err
	}
	return &gatewayv1.GetDeveloperStatsResponse{
		TotalVolumeIDR:    st.TotalVolumeIDR,
		TotalTransactions: st.TotalTransactions,
		AivoRevenueIDR:    st.AivoRevenueIDR,
	}, nil
}

func (s *Server) GetHighLevelFinancials(ctx context.Context, req *gatewayv1.GetHighLevelFinancialsRequest) (*gatewayv1.GetHighLevelFinancialsResponse, error) {
	if s.investor != "" && req.InvestorAuthToken != s.investor {
		return nil, fmt.Errorf("invalid investor token")
	}
	f, err := s.stats.GetPlatformFinancials(ctx)
	if err != nil {
		return nil, err
	}
	return &gatewayv1.GetHighLevelFinancialsResponse{
		TotalGTVIDR:            f.TotalGTVIDR,
		NetRevenueIDR:          f.NetRevenueIDR,
		SuccessRatePct:         f.SuccessRatePercentage,
		ActiveOrganizations:    f.ActiveOrganizations,
	}, nil
}

func (s *Server) UpdateDeveloperStatus(ctx context.Context, req *gatewayv1.UpdateDeveloperStatusRequest) (*gatewayv1.UpdateDeveloperStatusResponse, error) {
	acctType := "PERSONAL"
	if req.TargetStatus == "APPROVED_INSTITUTION" {
		acctType = "INSTITUTION"
	}
	kyc := req.TargetStatus
	if kyc == "APPROVED_INSTITUTION" {
		kyc = "APPROVED"
	}
	if err := s.orgRepo.UpdateKYCStatus(ctx, req.TargetOrganizationID, kyc, acctType); err != nil {
		return nil, err
	}
	s.logger.Info("developer status updated",
		"org", req.TargetOrganizationID,
		"status", req.TargetStatus,
		"reason", req.AuditReason,
	)
	return &gatewayv1.UpdateDeveloperStatusResponse{
		Status:    "UPDATED",
		UpdatedAt: time.Now().Unix(),
	}, nil
}

func (s *Server) EmergencyCircuitBreaker(ctx context.Context, req *gatewayv1.EmergencyCircuitBreakerRequest) (*gatewayv1.EmergencyCircuitBreakerResponse, error) {
	if err := s.txRepo.UpsertCircuitBreaker(ctx, req.Chain, req.HaltOperations); err != nil {
		return nil, err
	}
	return &gatewayv1.EmergencyCircuitBreakerResponse{
		SystemHaltState: req.HaltOperations,
		ChainHalted:     req.HaltOperations,
	}, nil
}

func (s *Server) InitiateDirectSwap(ctx context.Context, req *gatewayv1.InitiateDirectSwapRequest) (*gatewayv1.InitiateDirectSwapResponse, error) {
	fees := revenue.CalculateDynamicFee(req.FiatAmount, revenue.TierNonKYC)
	onramp := &model.OnrampInitRequest{
		AmountIdr:      req.FiatAmount,
		PaymentMethod:  req.PaymentMethod,
		WalletAddress:  req.DestinationWallet,
		Chain:          req.TargetChain,
		Token:          req.TargetToken,
		OrganizationID: req.OrganizationID,
	}
	resp, err := s.xendit.InitiateOnramp(ctx, onramp, fees, "B2B_WIDGET", 900)
	if err != nil {
		return nil, err
	}
	return &gatewayv1.InitiateDirectSwapResponse{
		AivoTxID:         resp.TransactionID,
		PaymentReference: resp.TransactionID,
	}, nil
}
