
package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"

	"github.com/example/promo-system/posts-service/model"
)


type PromoRepository struct {
	mock.Mock
}

func (m *PromoRepository) Create(ctx context.Context, p *model.Promo) error {
	return m.Called(ctx, p).Error(0)
}

func (m *PromoRepository) GetByID(ctx context.Context, id string) (*model.Promo, error) {
	args := m.Called(ctx, id)
	p, _ := args.Get(0).(*model.Promo)
	return p, args.Error(1)
}

func (m *PromoRepository) ListByOwner(ctx context.Context, ownerID string, limit, offset int32) ([]*model.Promo, error) {
	args := m.Called(ctx, ownerID, limit, offset)
	ps, _ := args.Get(0).([]*model.Promo)
	return ps, args.Error(1)
}

func (m *PromoRepository) Delete(ctx context.Context, id string) error {
	return m.Called(ctx, id).Error(0)
}


type Producer struct {
	mock.Mock
}

func (m *Producer) Publish(ctx context.Context, topic, key string, value any) error {
	return m.Called(ctx, topic, key, value).Error(0)
}

func (m *Producer) Close() error { return m.Called().Error(0) }
