






package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/example/promo-system/pkg/events"
	"github.com/example/promo-system/pkg/kafkax"
	"github.com/example/promo-system/stats-service/service"
)





func HandleUserRegistered(svc *service.Service) func(ctx context.Context, key string, value []byte) error {
	return func(ctx context.Context, key string, value []byte) error {
		var evt events.UserRegistered
		if err := json.Unmarshal(value, &evt); err != nil {
			return fmt.Errorf("user.registered unmarshal: %w", err)
		}
		if evt.UserID == "" {
			return fmt.Errorf("user.registered: empty user_id")
		}
		return svc.OnUserRegistered(ctx, evt.UserID, time.Unix(evt.RegisteredAt, 0).UTC())
	}
}


func HandlePromoCreated(svc *service.Service) func(ctx context.Context, key string, value []byte) error {
	return func(ctx context.Context, key string, value []byte) error {
		var evt events.PromoCreated
		if err := json.Unmarshal(value, &evt); err != nil {
			return fmt.Errorf("promo.created unmarshal: %w", err)
		}
		if evt.PromoID == "" || evt.OwnerID == "" {
			return fmt.Errorf("promo.created: missing ids")
		}
		return svc.OnPromoCreated(ctx, evt.PromoID, evt.OwnerID, time.Unix(evt.CreatedAt, 0).UTC())
	}
}



func RunConsumers(ctx context.Context, brokers []string, groupID string, svc *service.Service) (stop func(), errCh <-chan error) {
	errs := make(chan error, 2)

	userC := kafkax.NewConsumer(kafkax.ConsumerConfig{Brokers: brokers, GroupID: groupID, Topic: events.TopicUserRegistered})
	promoC := kafkax.NewConsumer(kafkax.ConsumerConfig{Brokers: brokers, GroupID: groupID, Topic: events.TopicPromoCreated})

	go func() { errs <- userC.Run(ctx, HandleUserRegistered(svc)) }()
	go func() { errs <- promoC.Run(ctx, HandlePromoCreated(svc)) }()

	return func() {
		userC.Close()
		promoC.Close()
	}, errs
}
