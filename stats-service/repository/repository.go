
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"

	"github.com/example/promo-system/stats-service/model"
)

var ErrNotFound = errors.New("stats: not found")

type StatsRepository interface {
	UpsertUser(ctx context.Context, userID string, registeredAt time.Time) error
	IncrementUserPromoCount(ctx context.Context, userID string) error
	UpsertPromo(ctx context.Context, p *model.PromoStat) error
	GetUserStat(ctx context.Context, userID string) (*model.UserStat, error)
	GetPromoStat(ctx context.Context, promoID string) (*model.PromoStat, error)
	TopUsers(ctx context.Context, limit int32) ([]*model.UserStat, error)
}

type pgStatsRepository struct {
	pool *pgxpool.Pool
}

func NewPostgres(pool *pgxpool.Pool) StatsRepository { return &pgStatsRepository{pool: pool} }




func (r *pgStatsRepository) UpsertUser(ctx context.Context, userID string, registeredAt time.Time) error {
	const q = `
		INSERT INTO user_stats (user_id, promo_count, registered_at)
		VALUES ($1, 0, $2)
		ON CONFLICT (user_id) DO UPDATE SET registered_at = EXCLUDED.registered_at
	`
	_, err := r.pool.Exec(ctx, q, userID, registeredAt)
	if err != nil {
		return fmt.Errorf("stats upsert user: %w", err)
	}
	return nil
}






func (r *pgStatsRepository) IncrementUserPromoCount(ctx context.Context, userID string) error {
	const q = `
		INSERT INTO user_stats (user_id, promo_count, registered_at)
		VALUES ($1, 1, now())
		ON CONFLICT (user_id) DO UPDATE SET promo_count = user_stats.promo_count + 1
	`
	_, err := r.pool.Exec(ctx, q, userID)
	if err != nil {
		return fmt.Errorf("stats inc promo_count: %w", err)
	}
	return nil
}



func (r *pgStatsRepository) UpsertPromo(ctx context.Context, p *model.PromoStat) error {
	const q = `
		INSERT INTO promo_stats (promo_id, owner_id, views, uses, created_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (promo_id) DO UPDATE SET owner_id = EXCLUDED.owner_id
	`
	_, err := r.pool.Exec(ctx, q, p.PromoID, p.OwnerID, p.Views, p.Uses, p.CreatedAt)
	if err != nil {
		return fmt.Errorf("stats upsert promo: %w", err)
	}
	return nil
}

func (r *pgStatsRepository) GetUserStat(ctx context.Context, userID string) (*model.UserStat, error) {
	const q = `SELECT user_id, promo_count, registered_at FROM user_stats WHERE user_id = $1`
	u := &model.UserStat{}
	err := r.pool.QueryRow(ctx, q, userID).Scan(&u.UserID, &u.PromoCount, &u.RegisteredAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("stats select user: %w", err)
	}
	return u, nil
}

func (r *pgStatsRepository) GetPromoStat(ctx context.Context, promoID string) (*model.PromoStat, error) {
	const q = `SELECT promo_id, owner_id, views, uses, created_at FROM promo_stats WHERE promo_id = $1`
	p := &model.PromoStat{}
	err := r.pool.QueryRow(ctx, q, promoID).Scan(&p.PromoID, &p.OwnerID, &p.Views, &p.Uses, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("stats select promo: %w", err)
	}
	return p, nil
}

func (r *pgStatsRepository) TopUsers(ctx context.Context, limit int32) ([]*model.UserStat, error) {
	if limit <= 0 {
		limit = 10
	}
	const q = `
		SELECT user_id, promo_count, registered_at
		FROM user_stats
		ORDER BY promo_count DESC, registered_at ASC
		LIMIT $1
	`
	rows, err := r.pool.Query(ctx, q, limit)
	if err != nil {
		return nil, fmt.Errorf("stats top users: %w", err)
	}
	defer rows.Close()
	var out []*model.UserStat
	for rows.Next() {
		u := &model.UserStat{}
		if err := rows.Scan(&u.UserID, &u.PromoCount, &u.RegisteredAt); err != nil {
			return nil, fmt.Errorf("stats scan top: %w", err)
		}
		out = append(out, u)
	}
	return out, rows.Err()
}
