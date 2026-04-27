



package service

import (
	"context"
	"errors"
	"time"

	"github.com/example/promo-system/stats-service/model"
	"github.com/example/promo-system/stats-service/repository"
)

var (
	ErrNotFound = errors.New("stats: not found")
)

type Service struct {
	repo repository.StatsRepository
}

func New(repo repository.StatsRepository) *Service { return &Service{repo: repo} }



func (s *Service) OnUserRegistered(ctx context.Context, userID string, registeredAt time.Time) error {
	return s.repo.UpsertUser(ctx, userID, registeredAt)
}




func (s *Service) OnPromoCreated(ctx context.Context, promoID, ownerID string, createdAt time.Time) error {
	if err := s.repo.UpsertPromo(ctx, &model.PromoStat{
		PromoID:   promoID,
		OwnerID:   ownerID,
		CreatedAt: createdAt,
	}); err != nil {
		return err
	}
	return s.repo.IncrementUserPromoCount(ctx, ownerID)
}



func (s *Service) GetUserStats(ctx context.Context, userID string) (*model.UserStat, error) {
	u, err := s.repo.GetUserStat(ctx, userID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrNotFound
	}
	return u, err
}

func (s *Service) GetPromoStats(ctx context.Context, promoID string) (*model.PromoStat, error) {
	p, err := s.repo.GetPromoStat(ctx, promoID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrNotFound
	}
	return p, err
}

func (s *Service) GetTopUsers(ctx context.Context, limit int32) ([]*model.UserStat, error) {
	return s.repo.TopUsers(ctx, limit)
}
