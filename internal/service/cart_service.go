package service

import (
	"context"
	"emoshop/internal/config"
	"emoshop/internal/model"
	"emoshop/internal/repository"
	"fmt"
)

type CartService interface {
	ManageCartItem(ctx context.Context, input model.Cart) (*model.Cart, error)
	GetCarts(ctx context.Context, username string) ([]model.Cart, error)
	DeleteCart(ctx context.Context, cartId int64) error
	DeleteCartAfterOrder(ctx context.Context, username string) error
}

type cartService struct {
	db		repository.CartRepository
	config	config.ProductCartOrderConfig
}

func NewCartService(db repository.CartRepository, config config.ProductCartOrderConfig) CartService {
	return &cartService{
		db: db,
		config: config,
	}
}

func (s *cartService) ManageCartItem(ctx context.Context, input model.Cart) (*model.Cart, error) {
	result, err := s.db.ManageCartItem(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to manage cart: %w", err)
	}
	return result, nil
}

func (s *cartService) GetCarts(ctx context.Context, username string) ([]model.Cart, error) {
	result, err := s.db.GetCarts(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("failed to get carts: %w", err)
	}
	return result, nil
}

func (s *cartService) DeleteCart(ctx context.Context, cartId int64) error {
	err := s.db.DeleteCart(ctx, cartId)
	if err != nil {
		return fmt.Errorf("failed to delete cart: %w", err)
	}
	return nil
}

func (s *cartService) DeleteCartAfterOrder(ctx context.Context, username string) error {
	err := s.db.DeleteCartAfterOrder(ctx, username)
	if err != nil {
		return fmt.Errorf("failed to delete cart after order: %w", err)
	}
	return nil
}