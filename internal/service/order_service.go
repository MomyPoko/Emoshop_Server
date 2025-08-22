package service

import (
	"context"
	"emoshop/internal/config"
	"emoshop/internal/model"
	"emoshop/internal/repository"
	"fmt"
)

type OrderService interface {
	CreateConfirmOrder(ctx context.Context, input []model.Order) ([]model.Order, error)
}

type orderService struct {
	db		repository.OrderRepository
	config	config.ProductCartOrderConfig
}

func NewOrderService(db repository.OrderRepository, config config.ProductCartOrderConfig) OrderService {
	return &orderService{
		db: db,
		config: config,
	}
}

func (s *orderService) CreateConfirmOrder(ctx context.Context, input []model.Order) ([]model.Order, error) {
	result, err := s.db.CreateConfirmOrder(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to confirm order: %w", err)
	}
	return result, nil
}