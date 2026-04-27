
package mocks

import (
	"context"
	"time"

	"github.com/stretchr/testify/mock"

	"github.com/example/promo-system/stats-service/model"
)


type StatsRepository struct {
	mock.Mock
}

func (m *StatsRepository) UpsertUser(ctx context.Context, userID string, registeredAt time.Time) error {
	return m.Called(ctx, userID, registeredAt).Error(0)
}

func (m *StatsRepository) IncrementUserPromoCount(ctx context.Context, userID string) error {
	return m.Called(ctx, userID).Error(0)
}

func (m *StatsRepository) UpsertPromo(ctx context.Context, p *model.PromoStat) error {
	return m.Called(ctx, p).Error(0)
}

func (m *StatsRepository) GetUserStat(ctx context.Context, userID string) (*model.UserStat, error) {
	args := m.Called(ctx, userID)
	u, _ := args.Get(0).(*model.UserStat)
	return u, args.Error(1)
}

func (m *StatsRepository) GetPromoStat(ctx context.Context, promoID string) (*model.PromoStat, error) {
	args := m.Called(ctx, promoID)
	p, _ := args.Get(0).(*model.PromoStat)
	return p, args.Error(1)
}

func (m *StatsRepository) TopUsers(ctx context.Context, limit int32) ([]*model.UserStat, error) {
	args := m.Called(ctx, limit)
	us, _ := args.Get(0).([]*model.UserStat)
	return us, args.Error(1)
}
