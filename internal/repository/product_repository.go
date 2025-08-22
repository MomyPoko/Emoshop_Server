package repository

import (
	"context"
	"emoshop/internal/model"

	"gorm.io/gorm"
)

const (
	limit = 5
)

type ProductRepository interface {
	CreateProduct(ctx context.Context, input model.Product) (*model.Product, error)
	GetAllProducts(ctx context.Context, lastId int64) (*GetProductsRes, error)
	GetProductById(ctx context.Context, product_id int64) (*model.Product, error)
	UpdateProductStock(ctx context.Context, items []StockAdjustment) error
}

type GetProductsRes struct {
	Products []model.Product
	NextPage  bool
}

type StockAdjustment struct {
	ProductID	int64
	StockAmount	int64
}

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{db: db}
}

func (r productRepository) CreateProduct(ctx context.Context, input model.Product) (*model.Product, error) {
	if err := r.db.WithContext(ctx).Create(&input).Error; err != nil {
		return nil, err
	}
	return &input, nil
}

func (r productRepository) GetAllProducts(ctx context.Context, lastId int64) (*GetProductsRes, error) {
	var products []model.Product

	if err := r.db.WithContext(ctx).
	Where("product_id > ?", lastId).
	Order("product_id ASC").
	Limit(limit + 1).
	Find(&products).Error; err != nil {
		return nil, err
	}

	nextPage := false
	if len(products) > limit {
		products = products[:limit]
    	nextPage = true
	}

	return &GetProductsRes{
		Products: products,
		NextPage: nextPage,
	}, nil
}

func (r productRepository) GetProductById(ctx context.Context, product_id int64) (*model.Product, error) {
	var product model.Product
	if err := r.db.WithContext(ctx).Find(&product, product_id).Error; err != nil {
		return nil, err
	}
	return &product, nil
}

func (r productRepository) UpdateProductStock(ctx context.Context, items []StockAdjustment) error {
	for _, adjust := range items {
		if err := r.db.WithContext(ctx).Model(&model.Product{}).
		Where("product_id", adjust.ProductID).
		Update("stock", gorm.Expr("stock + ?", adjust.StockAmount)).Error; err != nil {
			return err
		}
	}
	return nil
}