













package kafka_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/example/promo-system/pkg/events"
	"github.com/example/promo-system/pkg/testutil/fakekafka"
	"github.com/example/promo-system/pkg/testutil/pgtest"
	statskafka "github.com/example/promo-system/stats-service/kafka"
	"github.com/example/promo-system/stats-service/repository"
	"github.com/example/promo-system/stats-service/service"
)



func startConsumer(t *testing.T, topic string, broker *fakekafka.Broker, handler func(ctx context.Context, key string, value []byte) error) func() {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	c := fakekafka.NewConsumer(broker, topic)
	done := make(chan struct{})
	go func() {
		_ = c.Run(ctx, handler)
		close(done)
	}()
	return func() {
		cancel()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Error("consumer did not shut down in time")
		}
	}
}


func TestKafka_UserRegistered_PersistsUserStats(t *testing.T) {
	pool, cleanup := pgtest.NewDatabase(t, pgtest.MigrationsDir("stats"))
	defer cleanup()

	svc := service.New(repository.NewPostgres(pool))
	broker := fakekafka.NewBroker()
	handler := statskafka.HandleUserRegistered(svc)
	stop := startConsumer(t, events.TopicUserRegistered, broker, handler)
	defer stop()

	userID := uuid.NewString()
	registeredAt := int64(1_700_000_000)
	body, err := json.Marshal(events.UserRegistered{
		UserID:       userID,
		Email:        "alice@example.com",
		Username:     "alice",
		RegisteredAt: registeredAt,
	})
	require.NoError(t, err)
	broker.Publish(events.TopicUserRegistered, userID, body)

	
	require.Eventually(t, func() bool {
		u, err := svc.GetUserStats(context.Background(), userID)
		return err == nil && u != nil && u.UserID == userID
	}, 3*time.Second, 20*time.Millisecond, "consumer did not persist user_stats row")

	u, err := svc.GetUserStats(context.Background(), userID)
	require.NoError(t, err)
	assert.Equal(t, userID, u.UserID)
	assert.Equal(t, int32(0), u.PromoCount) 
	assert.Equal(t, registeredAt, u.RegisteredAt.Unix())
}




func TestKafka_PromoCreated_PersistsPromoAndIncrementsUser(t *testing.T) {
	pool, cleanup := pgtest.NewDatabase(t, pgtest.MigrationsDir("stats"))
	defer cleanup()

	svc := service.New(repository.NewPostgres(pool))
	broker := fakekafka.NewBroker()
	stop := startConsumer(t, events.TopicPromoCreated, broker, statskafka.HandlePromoCreated(svc))
	defer stop()

	ownerID := uuid.NewString()
	promoID := uuid.NewString()
	body, err := json.Marshal(events.PromoCreated{
		PromoID:         promoID,
		OwnerID:         ownerID,
		Code:            "SAVE10",
		DiscountPercent: 10,
		CreatedAt:       1_700_000_000,
	})
	require.NoError(t, err)
	broker.Publish(events.TopicPromoCreated, promoID, body)

	
	require.Eventually(t, func() bool {
		p, err := svc.GetPromoStats(context.Background(), promoID)
		return err == nil && p != nil && p.PromoID == promoID
	}, 3*time.Second, 20*time.Millisecond, "consumer did not persist promo_stats row")

	
	u, err := svc.GetUserStats(context.Background(), ownerID)
	require.NoError(t, err)
	assert.Equal(t, int32(1), u.PromoCount)

	
	
	
	secondPromoID := uuid.NewString()
	body2, _ := json.Marshal(events.PromoCreated{
		PromoID: secondPromoID, OwnerID: ownerID, Code: "SAVE20",
		DiscountPercent: 20, CreatedAt: 1_700_000_100,
	})
	broker.Publish(events.TopicPromoCreated, secondPromoID, body2)

	require.Eventually(t, func() bool {
		u, err := svc.GetUserStats(context.Background(), ownerID)
		return err == nil && u.PromoCount == 2
	}, 3*time.Second, 20*time.Millisecond, "promo_count did not reach 2")
}
