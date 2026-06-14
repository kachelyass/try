package grpc

import (
	"context"
	"errors"

	"github.com/example/marketplace-integration-service/internal/domain"
	"github.com/example/marketplace-integration-service/internal/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	service *service.IntegrationService
}

type MarketplaceIntegrationServiceServer interface {
	LinkExternalOrder(context.Context, *LinkExternalOrderRequest) (*LinkExternalOrderResponse, error)
	GetSyncState(context.Context, *GetSyncStateRequest) (*GetSyncStateResponse, error)
	MarkSyncFailed(context.Context, *MarkSyncFailedRequest) (*MarkSyncFailedResponse, error)
}

func NewServer(service *service.IntegrationService) *Server {
	return &Server{service: service}
}

type LinkExternalOrderRequest struct {
	IdempotencyKey  string `json:"idempotency_key"`
	Marketplace     string `json:"marketplace"`
	ExternalOrderID string `json:"external_order_id"`
	CRMOrderID      string `json:"crm_order_id"`
	Actor           string `json:"actor"`
}

type LinkExternalOrderResponse struct {
	LinkID   string `json:"link_id"`
	Status   string `json:"status"`
	Replayed bool   `json:"replayed"`
}

type GetSyncStateRequest struct {
	Marketplace     string `json:"marketplace"`
	ExternalOrderID string `json:"external_order_id"`
}

type GetSyncStateResponse struct {
	Marketplace            string `json:"marketplace"`
	ExternalOrderID        string `json:"external_order_id"`
	CRMOrderID             string `json:"crm_order_id"`
	Status                 string `json:"status"`
	NormalizedErrorCode    string `json:"normalized_error_code"`
	NormalizedErrorMessage string `json:"normalized_error_message"`
}

type MarkSyncFailedRequest struct {
	IdempotencyKey  string `json:"idempotency_key"`
	Marketplace     string `json:"marketplace"`
	ExternalOrderID string `json:"external_order_id"`
	RawError        string `json:"raw_error"`
	Actor           string `json:"actor"`
}

type MarkSyncFailedResponse struct {
	Status   string `json:"status"`
	Replayed bool   `json:"replayed"`
}

func RegisterMarketplaceIntegrationServiceServer(server *grpc.Server, handler *Server) {
	server.RegisterService(&grpc.ServiceDesc{
		ServiceName: "mis.v1.MarketplaceIntegrationService",
		HandlerType: (*MarketplaceIntegrationServiceServer)(nil),
		Methods: []grpc.MethodDesc{
			{MethodName: "LinkExternalOrder", Handler: linkExternalOrderHandler},
			{MethodName: "GetSyncState", Handler: getSyncStateHandler},
			{MethodName: "MarkSyncFailed", Handler: markSyncFailedHandler},
		},
		Streams:  []grpc.StreamDesc{},
		Metadata: "api/proto/mis/v1/integration.proto",
	}, handler)
}

func (s *Server) LinkExternalOrder(ctx context.Context, req *LinkExternalOrderRequest) (*LinkExternalOrderResponse, error) {
	link, replayed, err := s.service.LinkExternalOrder(ctx, service.LinkOrderCommand(*req))
	if err != nil {
		return nil, toStatus(err)
	}
	return &LinkExternalOrderResponse{LinkID: link.ID, Status: string(link.Status), Replayed: replayed}, nil
}

func (s *Server) GetSyncState(ctx context.Context, req *GetSyncStateRequest) (*GetSyncStateResponse, error) {
	state, err := s.service.GetSyncState(ctx, req.Marketplace, req.ExternalOrderID)
	if err != nil {
		return nil, toStatus(err)
	}
	resp := &GetSyncStateResponse{
		Marketplace:     string(state.Marketplace),
		ExternalOrderID: state.ExternalOrderID,
		CRMOrderID:      state.CRMOrderID,
		Status:          string(state.Status),
	}
	if state.NormalizedError != nil {
		resp.NormalizedErrorCode = state.NormalizedError.Code
		resp.NormalizedErrorMessage = state.NormalizedError.Message
	}
	return resp, nil
}

func (s *Server) MarkSyncFailed(ctx context.Context, req *MarkSyncFailedRequest) (*MarkSyncFailedResponse, error) {
	state, replayed, err := s.service.MarkSyncFailed(ctx, service.MarkFailedCommand(*req))
	if err != nil {
		return nil, toStatus(err)
	}
	return &MarkSyncFailedResponse{Status: string(state.Status), Replayed: replayed}, nil
}

func toStatus(err error) error {
	switch {
	case errors.Is(err, domain.ErrValidation), errors.Is(err, domain.ErrInvalidMarketplace):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, domain.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	default:
		return status.Error(codes.Internal, "internal error")
	}
}

func linkExternalOrderHandler(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	req := new(LinkExternalOrderRequest)
	if err := dec(req); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(*Server).LinkExternalOrder(ctx, req)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/mis.v1.MarketplaceIntegrationService/LinkExternalOrder"}
	handler := func(ctx context.Context, request any) (any, error) {
		return srv.(*Server).LinkExternalOrder(ctx, request.(*LinkExternalOrderRequest))
	}
	return interceptor(ctx, req, info, handler)
}

func getSyncStateHandler(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	req := new(GetSyncStateRequest)
	if err := dec(req); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(*Server).GetSyncState(ctx, req)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/mis.v1.MarketplaceIntegrationService/GetSyncState"}
	handler := func(ctx context.Context, request any) (any, error) {
		return srv.(*Server).GetSyncState(ctx, request.(*GetSyncStateRequest))
	}
	return interceptor(ctx, req, info, handler)
}

func markSyncFailedHandler(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	req := new(MarkSyncFailedRequest)
	if err := dec(req); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(*Server).MarkSyncFailed(ctx, req)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/mis.v1.MarketplaceIntegrationService/MarkSyncFailed"}
	handler := func(ctx context.Context, request any) (any, error) {
		return srv.(*Server).MarkSyncFailed(ctx, request.(*MarkSyncFailedRequest))
	}
	return interceptor(ctx, req, info, handler)
}
