package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/example/go-review-sample/internal/dto"
	"github.com/example/go-review-sample/internal/model"
	"github.com/example/go-review-sample/internal/repository"
)

type OrderService interface {
	PlaceOrder(ctx context.Context, req dto.CreateOrderRequest) (*model.Order, error)
	GetByID(ctx context.Context, id string) (*model.Order, error)
	ListByUser(ctx context.Context, userID string, limit, offset int) ([]model.Order, error)
}

type orderService struct {
	orderRepo   repository.OrderRepository
	productRepo repository.ProductRepository
	userRepo    repository.UserRepository
}

func NewOrderService(orderRepo repository.OrderRepository, productRepo repository.ProductRepository, userRepo repository.UserRepository) OrderService {
	return &orderService{orderRepo: orderRepo, productRepo: productRepo, userRepo: userRepo}
}

// PlaceOrder validates the requesting user, locks and decrements stock for
// every requested product, and persists the order atomically. If any item
// can't be fulfilled the whole order is rolled back.
func (s *orderService) PlaceOrder(ctx context.Context, req dto.CreateOrderRequest) (*model.Order, error) {
	if _, err := s.userRepo.GetByID(ctx, req.UserID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("lookup user: %w", err)
	}

	order := &model.Order{
		ID:     uuid.NewString(),
		UserID: req.UserID,
		Status: model.OrderStatusPending,
	}

	err := s.orderRepo.WithTx(ctx, func(tx pgx.Tx) error {
		var total int64

		for _, itemReq := range req.Items {
			product, err := s.productRepo.GetByIDForUpdate(ctx, tx, itemReq.ProductID)
			if err != nil {
				if errors.Is(err, repository.ErrNotFound) {
					return fmt.Errorf("%w: product %s", ErrProductNotFound, itemReq.ProductID)
				}
				return fmt.Errorf("lock product %s: %w", itemReq.ProductID, err)
			}

			if err := s.productRepo.DecrementStock(ctx, tx, product.ID, itemReq.Quantity); err != nil {
				if errors.Is(err, repository.ErrInsufficientStock) {
					return fmt.Errorf("%w: product %s", ErrInsufficientStock, product.Name)
				}
				return fmt.Errorf("decrement stock for %s: %w", product.ID, err)
			}

			lineTotal := product.PriceCents * int64(itemReq.Quantity)
			total += lineTotal

			order.Items = append(order.Items, model.OrderItem{
				ID:         uuid.NewString(),
				ProductID:  product.ID,
				Quantity:   itemReq.Quantity,
				PriceCents: product.PriceCents,
			})
		}

		order.TotalCents = total
		order.Status = model.OrderStatusConfirmed

		if err := s.orderRepo.CreateOrder(ctx, tx, order); err != nil {
			return fmt.Errorf("create order: %w", err)
		}

		for i := range order.Items {
			order.Items[i].OrderID = order.ID
			if err := s.orderRepo.CreateOrderItem(ctx, tx, &order.Items[i]); err != nil {
				return fmt.Errorf("create order item: %w", err)
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return order, nil
}

func (s *orderService) GetByID(ctx context.Context, id string) (*model.Order, error) {
	o, err := s.orderRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, fmt.Errorf("get order: %w", err)
	}
	return o, nil
}

func (s *orderService) ListByUser(ctx context.Context, userID string, limit, offset int) ([]model.Order, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return s.orderRepo.ListByUser(ctx, userID, limit, offset)
}
