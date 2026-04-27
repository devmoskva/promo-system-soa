


package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/example/promo-system/pkg/events"
	"github.com/example/promo-system/pkg/kafkax"
	"github.com/example/promo-system/posts-service/model"
	"github.com/example/promo-system/posts-service/repository"
)

var (
	ErrInvalidOwner    = errors.New("invalid owner_id")
	ErrInvalidCode     = errors.New("invalid code")
	ErrInvalidDiscount = errors.New("discount must be between 1 and 100")
	ErrDuplicateCode   = errors.New("promo code already exists")
	ErrNotFound        = errors.New("promo not found")
)

type Clock interface{ Now() time.Time }
type realClock struct{}

func (realClock) Now() time.Time { return time.Now().UTC() }

type Service struct {
	repo     repository.PromoRepository
	producer kafkax.Producer
	clock    Clock
}

type Option func(*Service)

func WithClock(c Clock) Option { return func(s *Service) { s.clock = c } }

func New(repo repository.PromoRepository, producer kafkax.Producer, opts ...Option) *Service {
	s := &Service{repo: repo, producer: producer, clock: realClock{}}
	for _, o := range opts {
		o(s)
	}
	return s
}



type CreatePromoInput struct {
	OwnerID         string
	Code            string
	Description     string
	DiscountPercent int32
}

func (s *Service) CreatePromo(ctx context.Context, in CreatePromoInput) (*model.Promo, error) {
	if _, err := uuid.Parse(in.OwnerID); err != nil {
		return nil, ErrInvalidOwner
	}
	code := strings.TrimSpace(in.Code)
	if len(code) < 3 || len(code) > 64 {
		return nil, ErrInvalidCode
	}
	if in.DiscountPercent < 1 || in.DiscountPercent > 100 {
		return nil, ErrInvalidDiscount
	}

	p := &model.Promo{
		ID:              uuid.NewString(),
		OwnerID:         in.OwnerID,
		Code:            code,
		Description:     in.Description,
		DiscountPercent: in.DiscountPercent,
		CreatedAt:       s.clock.Now(),
	}

	if err := s.repo.Create(ctx, p); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return nil, ErrDuplicateCode
		}
		return nil, err
	}

	evt := events.PromoCreated{
		PromoID:         p.ID,
		OwnerID:         p.OwnerID,
		Code:            p.Code,
		DiscountPercent: p.DiscountPercent,
		CreatedAt:       p.CreatedAt.Unix(),
	}
	if err := s.producer.Publish(ctx, events.TopicPromoCreated, p.ID, evt); err != nil {
		
		
		
		return p, fmt.Errorf("publish promo.created: %w", err)
	}
	return p, nil
}

func (s *Service) GetPromo(ctx context.Context, id string) (*model.Promo, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, ErrNotFound
	}
	p, err := s.repo.GetByID(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrNotFound
	}
	return p, err
}

func (s *Service) ListPromos(ctx context.Context, ownerID string, limit, offset int32) ([]*model.Promo, error) {
	if _, err := uuid.Parse(ownerID); err != nil {
		return nil, ErrInvalidOwner
	}
	return s.repo.ListByOwner(ctx, ownerID, limit, offset)
}

func (s *Service) DeletePromo(ctx context.Context, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return ErrNotFound
	}
	err := s.repo.Delete(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return ErrNotFound
	}
	return err
}
