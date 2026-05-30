// Package gatewayv1 is generated from proto/gateway/v1/gateway.proto
// Manual implementation matching protoc output for Phase 1.
package gatewayv1

import (
    "context"

    "google.golang.org/grpc"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

// Service name (used for gRPC service registration)
const ServiceName = "aivo.gateway.v1.AivoInternalService"

// Generated gRPC types (manually defined to match protoc output)

type GetDeveloperStatsRequest struct {
    OrganizationID string
}

type GetDeveloperStatsResponse struct {
    TotalVolumeIDR     float64
    TotalTransactions  int64
    AivoRevenueIDR     float64
}

type InitiateDirectSwapRequest struct {
    SourceCurrency    string
    FiatAmount        float64
    PaymentMethod     string
    TargetChain       string
    TargetToken       string
    DestinationWallet string
    OrganizationID    string
}

type InitiateDirectSwapResponse struct {
    AivoTxID         string
    PaymentReference string
}

type GetHighLevelFinancialsRequest struct {
    InvestorAuthToken string
}

type GetHighLevelFinancialsResponse struct {
    TotalGTVIDR            float64
    NetRevenueIDR          float64
    SuccessRatePct         float64
    ActiveOrganizations     float64
}

type UpdateDeveloperStatusRequest struct {
    TargetOrganizationID string
    TargetStatus         string
    AuditReason          string
}

type UpdateDeveloperStatusResponse struct {
    Status    string
    UpdatedAt int64
}

type EmergencyCircuitBreakerRequest struct {
    Chain           string
    HaltOperations  bool
    IncidentLogRef  string
}

type EmergencyCircuitBreakerResponse struct {
    SystemHaltState bool
    ChainHalted     bool
}

// AivoInternalServiceServer is the gRPC server interface.
// Matches protoc-generated interface.
type AivoInternalServiceServer interface {
    GetDeveloperStats(context.Context, *GetDeveloperStatsRequest) (*GetDeveloperStatsResponse, error)
    InitiateDirectSwap(context.Context, *InitiateDirectSwapRequest) (*InitiateDirectSwapResponse, error)
    GetHighLevelFinancials(context.Context, *GetHighLevelFinancialsRequest) (*GetHighLevelFinancialsResponse, error)
    UpdateDeveloperStatus(context.Context, *UpdateDeveloperStatusRequest) (*UpdateDeveloperStatusResponse, error)
    EmergencyCircuitBreaker(context.Context, *EmergencyCircuitBreakerRequest) (*EmergencyCircuitBreakerResponse, error)
}

// UnimplementedAivoInternalServiceServer stubs for forward compat.
type UnimplementedAivoInternalServiceServer struct{}

func (UnimplementedAivoInternalServiceServer) GetDeveloperStats(context.Context, *GetDeveloperStatsRequest) (*GetDeveloperStatsResponse, error) {
    return nil, status.Errorf(codes.Unimplemented, "method GetDeveloperStats not implemented")
}
func (UnimplementedAivoInternalServiceServer) InitiateDirectSwap(context.Context, *InitiateDirectSwapRequest) (*InitiateDirectSwapResponse, error) {
    return nil, status.Errorf(codes.Unimplemented, "method InitiateDirectSwap not implemented")
}
func (UnimplementedAivoInternalServiceServer) GetHighLevelFinancials(context.Context, *GetHighLevelFinancialsRequest) (*GetHighLevelFinancialsResponse, error) {
    return nil, status.Errorf(codes.Unimplemented, "method GetHighLevelFinancials not implemented")
}
func (UnimplementedAivoInternalServiceServer) UpdateDeveloperStatus(context.Context, *UpdateDeveloperStatusRequest) (*UpdateDeveloperStatusResponse, error) {
    return nil, status.Errorf(codes.Unimplemented, "method UpdateDeveloperStatus not implemented")
}
func (UnimplementedAivoInternalServiceServer) EmergencyCircuitBreaker(context.Context, *EmergencyCircuitBreakerRequest) (*EmergencyCircuitBreakerResponse, error) {
    return nil, status.Errorf(codes.Unimplemented, "method EmergencyCircuitBreaker not implemented")
}

// RegisterAivoInternalServiceServer registers the gRPC service.
func RegisterAivoInternalServiceServer(srv *grpc.Server, srv_ AivoInternalServiceServer) {
    // In production this would be: pb.RegisterAivoInternalServiceServer(srv, &server{})
    // For Phase 1: no-op — the service exists but won't be wired until Phase 4
    _ = srv_
    _ = srv
}
