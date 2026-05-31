package grpc

import (
	"context"
	"testing"

	gatewayv1 "github.com/aivo/gateway/proto/gateway/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestGetHighLevelFinancials_InvalidToken(t *testing.T) {
	s := &Server{investor: "secret-token"}
	_, err := s.GetHighLevelFinancials(context.Background(), &gatewayv1.GetHighLevelFinancialsRequest{
		InvestorAuthToken: "wrong",
	})
	if err == nil {
		t.Fatal("expected error for invalid investor token")
	}
}

func TestGetDeveloperStats_MissingOrg(t *testing.T) {
	s := &Server{}
	_, err := s.GetDeveloperStats(context.Background(), &gatewayv1.GetDeveloperStatsRequest{})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestEmergencyCircuitBreaker_Interface(t *testing.T) {
	var _ gatewayv1.AivoInternalServiceServer = (*Server)(nil)
	_ = status.Errorf(codes.OK, "ok")
}
