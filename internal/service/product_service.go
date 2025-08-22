package service

import (
	"context"
	"emoshop/internal/config"
	"emoshop/internal/model"
	"emoshop/internal/repository"
	"fmt"
)

type ProductService interface {
	CreateProduct(ctx context.Context, input model.Product) (*model.Product, error)
	GetAllProducts(ctx context.Context, lastId int64) (*repository.GetProductsRes, error)
	GetProductById(ctx context.Context, product_id int64) (*model.Product, error)
	UpdateProductStock(ctx context.Context, items []repository.StockAdjustment) error
}	

type productService struct {
	db 		repository.ProductRepository
	config 	config.ProductCartOrderConfig
}

func NewProductService(db repository.ProductRepository, config config.ProductCartOrderConfig) ProductService {
	return &productService{
		db: 	db,
		config: config,
	}
}

func (s *productService) CreateProduct(ctx context.Context, input model.Product) (*model.Product, error) {
	result, err := s.db.CreateProduct(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to create product: %w", err)
	}
	return result, nil
}

func (s *productService) GetAllProducts(ctx context.Context, lastId int64) (*repository.GetProductsRes, error) {
	result, err := s.db.GetAllProducts(ctx, lastId)
	if err != nil {
		return nil, fmt.Errorf("failed to get all products: %w", err)
	}
	return result, nil
}

func (s *productService) GetProductById(ctx context.Context, product_id int64) (*model.Product, error) {
	result, err := s.db.GetProductById(ctx, product_id)
	if err != nil {
		return nil, fmt.Errorf("failed to get product by ID: %w", err)
	}
	return result, nil
}

func (s *productService) UpdateProductStock(ctx context.Context, items []repository.StockAdjustment) error {
	err := s.db.UpdateProductStock(ctx, items)
	if err != nil {
		return fmt.Errorf("failed to update product stock: %w", err)
	}
	return nil
}