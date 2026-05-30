package gatewayv1

import (
    "testing"
)

func TestServiceName(t *testing.T) {
    if ServiceName != "aivo.gateway.v1.AivoInternalService" {
        t.Errorf("ServiceName = %q, want aivo.gateway.v1.AivoInternalService", ServiceName)
    }
}

func TestUnimplementedServers(t *testing.T) {
    srv := &UnimplementedAivoInternalServiceServer{}

    _, err := srv.GetDeveloperStats(nil, nil)
    if err == nil {
        t.Error("GetDeveloperStats should return Unimplemented error")
    }

    _, err = srv.InitiateDirectSwap(nil, nil)
    if err == nil {
        t.Error("InitiateDirectSwap should return Unimplemented error")
    }

    _, err = srv.EmergencyCircuitBreaker(nil, nil)
    if err == nil {
        t.Error("EmergencyCircuitBreaker should return Unimplemented error")
    }
}
