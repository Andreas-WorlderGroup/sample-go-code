package model

import "time"

type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusConfirmed OrderStatus = "confirmed"
	OrderStatusCancelled OrderStatus = "cancelled"
)

// Order represents a purchase made by a user, made up of one or more items.
type Order struct {
	ID         string      `json:"id" db:"id"`
	UserID     string      `json:"user_id" db:"user_id"`
	Status     OrderStatus `json:"status" db:"status"`
	TotalCents int64       `json:"total_cents" db:"total_cents"`
	Items      []OrderItem `json:"items,omitempty" db:"-"`
	CreatedAt  time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at" db:"updated_at"`
}

// OrderItem is a single product line within an order. PriceCents is captured
// at order time so historical orders aren't affected by later price changes.
type OrderItem struct {
	ID         string `json:"id" db:"id"`
	OrderID    string `json:"order_id" db:"order_id"`
	ProductID  string `json:"product_id" db:"product_id"`
	Quantity   int    `json:"quantity" db:"quantity"`
	PriceCents int64  `json:"price_cents" db:"price_cents"`
}
