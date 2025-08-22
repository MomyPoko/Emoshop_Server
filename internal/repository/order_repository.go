package repository

import (
	"context"
	"emoshop/internal/model"

	"gorm.io/gorm"
)

type OrderRepository interface {
	CreateConfirmOrder(ctx context.Context, input []model.Order) ([]model.Order, error)
}

type orderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) CreateConfirmOrder(ctx context.Context, input []model.Order) ([]model.Order, error) {
	//new cart
	if err := r.db.WithContext(ctx).Create(&input).Error; err != nil {
		return nil, err
	}

	var orders []model.Order
	if err := r.db.WithContext(ctx).
		Preload("Product").
		Where("username = ?", input[0].Username).
		Order("created_at DESC").
		Limit(len(input)).
		Find(&orders).Error; err != nil {
		return nil, err
	}

	return orders, nil
}