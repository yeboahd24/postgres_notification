package service

import (
	"context"
	"fmt"

	"pg-notify-poc/internal/model"
	"pg-notify-poc/internal/repository"
)

type OrderService interface {
	Create(ctx context.Context, req model.CreateOrderRequest) (*model.Order, error)
}

type orderService struct {
	repo         repository.OrderRepository
	notification NotificationService
}

func NewOrder(repo repository.OrderRepository, notification NotificationService) OrderService {
	return &orderService{
		repo:         repo,
		notification: notification,
	}
}

func (s *orderService) Create(ctx context.Context, req model.CreateOrderRequest) (*model.Order, error) {
	order, err := s.repo.Create(ctx, req.UserID, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("create order: %w", err)
	}

	return order, nil
}