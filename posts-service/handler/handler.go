



package handler

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	postspb "github.com/example/promo-system/proto/posts"
	"github.com/example/promo-system/posts-service/model"
	"github.com/example/promo-system/posts-service/service"
)

type GRPCServer struct {
	postspb.UnimplementedPostsServiceServer
	svc *service.Service
}

func New(svc *service.Service) *GRPCServer { return &GRPCServer{svc: svc} }

func (h *GRPCServer) CreatePromo(ctx context.Context, req *postspb.CreatePromoRequest) (*postspb.CreatePromoResponse, error) {
	p, err := h.svc.CreatePromo(ctx, service.CreatePromoInput{
		OwnerID:         req.GetOwnerId(),
		Code:            req.GetCode(),
		Description:     req.GetDescription(),
		DiscountPercent: req.GetDiscountPercent(),
	})
	if err != nil {
		return nil, toStatus(err)
	}
	return &postspb.CreatePromoResponse{Promo: toProto(p)}, nil
}

func (h *GRPCServer) GetPromo(ctx context.Context, req *postspb.GetPromoRequest) (*postspb.GetPromoResponse, error) {
	p, err := h.svc.GetPromo(ctx, req.GetId())
	if err != nil {
		return nil, toStatus(err)
	}
	return &postspb.GetPromoResponse{Promo: toProto(p)}, nil
}

func (h *GRPCServer) ListPromos(ctx context.Context, req *postspb.ListPromosRequest) (*postspb.ListPromosResponse, error) {
	ps, err := h.svc.ListPromos(ctx, req.GetOwnerId(), req.GetLimit(), req.GetOffset())
	if err != nil {
		return nil, toStatus(err)
	}
	out := make([]*postspb.Promo, 0, len(ps))
	for _, p := range ps {
		out = append(out, toProto(p))
	}
	return &postspb.ListPromosResponse{Promos: out}, nil
}

func (h *GRPCServer) DeletePromo(ctx context.Context, req *postspb.DeletePromoRequest) (*postspb.DeletePromoResponse, error) {
	if err := h.svc.DeletePromo(ctx, req.GetId()); err != nil {
		return nil, toStatus(err)
	}
	return &postspb.DeletePromoResponse{Success: true}, nil
}

func toProto(p *model.Promo) *postspb.Promo {
	return &postspb.Promo{
		Id:              p.ID,
		OwnerId:         p.OwnerID,
		Code:            p.Code,
		Description:     p.Description,
		DiscountPercent: p.DiscountPercent,
		CreatedAt:       p.CreatedAt.Unix(),
	}
}



func toStatus(err error) error {
	switch {
	case errors.Is(err, service.ErrInvalidOwner),
		errors.Is(err, service.ErrInvalidCode),
		errors.Is(err, service.ErrInvalidDiscount):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, service.ErrDuplicateCode):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, service.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	default:
		return status.Error(codes.Internal, "internal error")
	}
}
