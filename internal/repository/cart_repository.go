package repository

import (
	"context"
	"emoshop/internal/model"

	"gorm.io/gorm"
)

type CartRepository interface {
	ManageCartItem(ctx context.Context, input model.Cart) (*model.Cart, error)
	GetCarts(ctx context.Context, username string) ([]model.Cart, error)
	DeleteCart(ctx context.Context, cartId int64) error
	DeleteCartAfterOrder(ctx context.Context, username string) error
}

type cartRepository struct {
	db *gorm.DB
}

func NewCartRepository(db *gorm.DB) CartRepository {
	return &cartRepository{db: db}
}

func (r cartRepository) GetCarts(ctx context.Context, username string) ([]model.Cart, error) {
	var carts []model.Cart
	if err := r.db.WithContext(ctx).
	Where("username = ?",username).
	Preload("Product").
	Find(&carts).Error; err != nil {
		return nil, err
	}
	return carts, nil
}

func (r cartRepository) ManageCartItem(ctx context.Context, input model.Cart) (*model.Cart, error) {
	var cart model.Cart

	// check cart ของ user
	err := r.db.WithContext(ctx).
		Preload("Product").
		Where("username = ? AND product_id = ?", input.Username, input.ProductID).
		First(&cart).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// new cart
			if err := r.db.WithContext(ctx).Create(&input).Error; err != nil {
				return nil, err
			}

			if err := r.db.WithContext(ctx).
				Preload("Product").
				First(&input, input.CartID).Error; err != nil {
				return nil, err
			}
			return &input, nil
		}
		return nil, err
	}

	// manage cart
	cart.Qty += input.Qty
	if err := r.db.WithContext(ctx).Save(&cart).Error; err != nil {
		return nil, err
	}
	return &cart, nil
}

func (r cartRepository) DeleteCart(ctx context.Context, cartId int64) error {
	return r.db.WithContext(ctx).Delete(&model.Cart{}, cartId).Error
}

func (r cartRepository) DeleteCartAfterOrder(ctx context.Context, username string) error {
	if err := r.db.WithContext(ctx).
		Where("username = ?", username).
		Delete(&model.Cart{}).Error; err != nil {
		return err
	}
	return nil
}
