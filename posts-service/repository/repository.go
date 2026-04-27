


package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"

	"github.com/example/promo-system/posts-service/model"
)

var (
	ErrNotFound  = errors.New("promos: not found")
	ErrDuplicate = errors.New("promos: duplicate code")
)

type PromoRepository interface {
	Create(ctx context.Context, p *model.Promo) error
	GetByID(ctx context.Context, id string) (*model.Promo, error)
	ListByOwner(ctx context.Context, ownerID string, limit, offset int32) ([]*model.Promo, error)
	Delete(ctx context.Context, id string) error
}

type pgPromoRepository struct {
	pool *pgxpool.Pool
}

func NewPostgres(pool *pgxpool.Pool) PromoRepository { return &pgPromoRepository{pool: pool} }

func (r *pgPromoRepository) Create(ctx context.Context, p *model.Promo) error {
	const q = `
		INSERT INTO promos (id, owner_id, code, description, discount_percent, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.pool.Exec(ctx, q, p.ID, p.OwnerID, p.Code, p.Description, p.DiscountPercent, p.CreatedAt)
	if err != nil {
		msg := err.Error()
		if contains(msg, "23505") || contains(msg, "duplicate key") {
			return ErrDuplicate
		}
		return fmt.Errorf("promos insert: %w", err)
	}
	return nil
}

func (r *pgPromoRepository) GetByID(ctx context.Context, id string) (*model.Promo, error) {
	const q = `
		SELECT id, owner_id, code, description, discount_percent, created_at
		FROM promos WHERE id = $1
	`
	p := &model.Promo{}
	err := r.pool.QueryRow(ctx, q, id).Scan(&p.ID, &p.OwnerID, &p.Code, &p.Description, &p.DiscountPercent, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("promos select by id: %w", err)
	}
	return p, nil
}

func (r *pgPromoRepository) ListByOwner(ctx context.Context, ownerID string, limit, offset int32) ([]*model.Promo, error) {
	const q = `
		SELECT id, owner_id, code, description, discount_percent, created_at
		FROM promos
		WHERE owner_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.pool.Query(ctx, q, ownerID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("promos list: %w", err)
	}
	defer rows.Close()

	var out []*model.Promo
	for rows.Next() {
		p := &model.Promo{}
		if err := rows.Scan(&p.ID, &p.OwnerID, &p.Code, &p.Description, &p.DiscountPercent, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("promos scan: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *pgPromoRepository) Delete(ctx context.Context, id string) error {
	const q = `DELETE FROM promos WHERE id = $1`
	tag, err := r.pool.Exec(ctx, q, id)
	if err != nil {
		return fmt.Errorf("promos delete: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}



func contains(hay, needle string) bool {
	return len(hay) >= len(needle) && indexOf(hay, needle) >= 0
}
func indexOf(hay, needle string) int {
	for i := 0; i+len(needle) <= len(hay); i++ {
		if hay[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}
