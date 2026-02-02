package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"pg-notify-poc/internal/model"
)

type OrderRepository interface {
	Create(ctx context.Context, userID int, amount float64) (*model.Order, error)
}

type orderRepo struct {
	pool *pgxpool.Pool
}

func NewOrder(pool *pgxpool.Pool) OrderRepository {
	return &orderRepo{pool: pool}
}

func (r *orderRepo) Create(ctx context.Context, userID int, amount float64) (*model.Order, error) {
	query := `
		INSERT INTO orders (user_id, amount, status) 
		VALUES ($1, $2, 'pending') 
		RETURNING id, user_id, amount, status, created_at
	`

	var order model.Order
	err := r.pool.QueryRow(ctx, query, userID, amount).Scan(
		&order.ID,
		&order.UserID,
		&order.Amount,
		&order.Status,
		&order.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create order: %w", err)
	}

	return &order, nil
}