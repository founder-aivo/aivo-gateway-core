package gatewayv1

import (
	"context"

	"google.golang.org/grpc"
)

// RegisterAivoInternalServiceServer registers the internal gRPC service.
func RegisterAivoInternalServiceServer(s *grpc.Server, srv AivoInternalServiceServer) {
	s.RegisterService(&AivoInternalService_ServiceDesc, srv)
}

// AivoInternalService_ServiceDesc is the grpc.ServiceDesc for AivoInternalService.
var AivoInternalService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: ServiceName,
	HandlerType: (*AivoInternalServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "GetDeveloperStats",
			Handler:    _AivoInternalService_GetDeveloperStats_Handler,
		},
		{
			MethodName: "InitiateDirectSwap",
			Handler:    _AivoInternalService_InitiateDirectSwap_Handler,
		},
		{
			MethodName: "GetHighLevelFinancials",
			Handler:    _AivoInternalService_GetHighLevelFinancials_Handler,
		},
		{
			MethodName: "UpdateDeveloperStatus",
			Handler:    _AivoInternalService_UpdateDeveloperStatus_Handler,
		},
		{
			MethodName: "EmergencyCircuitBreaker",
			Handler:    _AivoInternalService_EmergencyCircuitBreaker_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "gateway/v1/gateway.proto",
}

func _AivoInternalService_GetDeveloperStats_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetDeveloperStatsRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AivoInternalServiceServer).GetDeveloperStats(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: ServiceName + "/GetDeveloperStats"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AivoInternalServiceServer).GetDeveloperStats(ctx, req.(*GetDeveloperStatsRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _AivoInternalService_InitiateDirectSwap_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(InitiateDirectSwapRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AivoInternalServiceServer).InitiateDirectSwap(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: ServiceName + "/InitiateDirectSwap"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AivoInternalServiceServer).InitiateDirectSwap(ctx, req.(*InitiateDirectSwapRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _AivoInternalService_GetHighLevelFinancials_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetHighLevelFinancialsRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AivoInternalServiceServer).GetHighLevelFinancials(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: ServiceName + "/GetHighLevelFinancials"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AivoInternalServiceServer).GetHighLevelFinancials(ctx, req.(*GetHighLevelFinancialsRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _AivoInternalService_UpdateDeveloperStatus_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(UpdateDeveloperStatusRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AivoInternalServiceServer).UpdateDeveloperStatus(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: ServiceName + "/UpdateDeveloperStatus"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AivoInternalServiceServer).UpdateDeveloperStatus(ctx, req.(*UpdateDeveloperStatusRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _AivoInternalService_EmergencyCircuitBreaker_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(EmergencyCircuitBreakerRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AivoInternalServiceServer).EmergencyCircuitBreaker(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: ServiceName + "/EmergencyCircuitBreaker"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(AivoInternalServiceServer).EmergencyCircuitBreaker(ctx, req.(*EmergencyCircuitBreakerRequest))
	}
	return interceptor(ctx, in, info, handler)
}
