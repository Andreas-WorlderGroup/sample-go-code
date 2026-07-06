package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/example/go-review-sample/internal/model"
)

// OrderRepository defines persistence operations for orders. Order creation
// spans multiple tables (orders + order_items) and touches product stock,
// so callers coordinate the transaction via WithTx and the *ForUpdate /
// Decrement helpers on ProductRepository.
type OrderRepository interface {
	// WithTx runs fn inside a DB transaction, committing on success and
	// rolling back if fn returns an error (or panics).
	WithTx(ctx context.Context, fn func(tx pgx.Tx) error) error

	CreateOrder(ctx context.Context, tx pgx.Tx, o *model.Order) error
	CreateOrderItem(ctx context.Context, tx pgx.Tx, item *model.OrderItem) error

	GetByID(ctx context.Context, id string) (*model.Order, error)
	ListByUser(ctx context.Context, userID string, limit, offset int) ([]model.Order, error)
}

type orderRepository struct {
	db *pgxpool.Pool
}

func NewOrderRepository(db *pgxpool.Pool) OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) WithTx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}

	defer func() {
		// If Commit already succeeded this is a no-op; pgx returns
		// pgx.ErrTxClosed which we intentionally ignore here.
		_ = tx.Rollback(ctx)
	}()

	if err := fn(tx); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

func (r *orderRepository) CreateOrder(ctx context.Context, tx pgx.Tx, o *model.Order) error {
	const q = `
		INSERT INTO orders (id, user_id, status, total_cents, created_at, updated_at)
		VALUES ($1, $2, $3, $4, now(), now())
		RETURNING created_at, updated_at`

	return tx.QueryRow(ctx, q, o.ID, o.UserID, o.Status, o.TotalCents).
		Scan(&o.CreatedAt, &o.UpdatedAt)
}

func (r *orderRepository) CreateOrderItem(ctx context.Context, tx pgx.Tx, item *model.OrderItem) error {
	const q = `
		INSERT INTO order_items (id, order_id, product_id, quantity, price_cents)
		VALUES ($1, $2, $3, $4, $5)`

	_, err := tx.Exec(ctx, q, item.ID, item.OrderID, item.ProductID, item.Quantity, item.PriceCents)
	if err != nil {
		return fmt.Errorf("insert order item: %w", err)
	}
	return nil
}

func (r *orderRepository) GetByID(ctx context.Context, id string) (*model.Order, error) {
	const orderQ = `
		SELECT id, user_id, status, total_cents, created_at, updated_at
		FROM orders WHERE id = $1`

	o := &model.Order{}
	err := r.db.QueryRow(ctx, orderQ, id).Scan(
		&o.ID, &o.UserID, &o.Status, &o.TotalCents, &o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get order: %w", err)
	}

	const itemsQ = `
		SELECT id, order_id, product_id, quantity, price_cents
		FROM order_items WHERE order_id = $1`

	rows, err := r.db.Query(ctx, itemsQ, id)
	if err != nil {
		return nil, fmt.Errorf("get order items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item model.OrderItem
		if err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.Quantity, &item.PriceCents); err != nil {
			return nil, fmt.Errorf("scan order item: %w", err)
		}
		o.Items = append(o.Items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate order items: %w", err)
	}

	return o, nil
}

func (r *orderRepository) ListByUser(ctx context.Context, userID string, limit, offset int) ([]model.Order, error) {
	const q = `
		SELECT id, user_id, status, total_cents, created_at, updated_at
		FROM orders
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.db.Query(ctx, q, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	defer rows.Close()

	var orders []model.Order
	for rows.Next() {
		var o model.Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.Status, &o.TotalCents, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan order: %w", err)
		}
		orders = append(orders, o)
	}
	// Note: this returns orders without their items (N+1 avoidance);
	// callers that need items should fetch via GetByID per order.
	return orders, rows.Err()
}
