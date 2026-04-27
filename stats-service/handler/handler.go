
package handler

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	statspb "github.com/example/promo-system/proto/stats"
	"github.com/example/promo-system/stats-service/service"
)

type GRPCServer struct {
	statspb.UnimplementedStatsServiceServer
	svc *service.Service
}

func New(svc *service.Service) *GRPCServer { return &GRPCServer{svc: svc} }

func (h *GRPCServer) GetUserStats(ctx context.Context, req *statspb.GetUserStatsRequest) (*statspb.GetUserStatsResponse, error) {
	u, err := h.svc.GetUserStats(ctx, req.GetUserId())
	if err != nil {
		return nil, toStatus(err)
	}
	return &statspb.GetUserStatsResponse{
		UserId:       u.UserID,
		PromoCount:   u.PromoCount,
		RegisteredAt: u.RegisteredAt.Unix(),
	}, nil
}

func (h *GRPCServer) GetPromoStats(ctx context.Context, req *statspb.GetPromoStatsRequest) (*statspb.GetPromoStatsResponse, error) {
	p, err := h.svc.GetPromoStats(ctx, req.GetPromoId())
	if err != nil {
		return nil, toStatus(err)
	}
	return &statspb.GetPromoStatsResponse{
		PromoId: p.PromoID,
		Views:   p.Views,
		Uses:    p.Uses,
	}, nil
}

func (h *GRPCServer) GetTopUsers(ctx context.Context, req *statspb.GetTopUsersRequest) (*statspb.GetTopUsersResponse, error) {
	users, err := h.svc.GetTopUsers(ctx, req.GetLimit())
	if err != nil {
		return nil, toStatus(err)
	}
	out := make([]*statspb.TopUser, 0, len(users))
	for _, u := range users {
		out = append(out, &statspb.TopUser{UserId: u.UserID, PromoCount: u.PromoCount})
	}
	return &statspb.GetTopUsersResponse{Users: out}, nil
}

func toStatus(err error) error {
	switch {
	case errors.Is(err, service.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	default:
		return status.Error(codes.Internal, "internal error")
	}
}
