package repository

import (
	"context"
	"emoshop/internal/config"
	"emoshop/internal/model"
	"emoshop/pkg/random"
	"testing"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
)

var (
	testProductRepo ProductRepository
	TestCartRepo    CartRepository
	TestOrderRepo   OrderRepository 
)

func TestConnectProductCartOrderDB(t *testing.T) {
	err := godotenv.Load("../../cmd/product_cart_order/product_cart_order.env")
	assert.NoError(t, err)

	cfg, err := config.LoadProductCartOrderConfig("../../cmd/product_cart_order")
	assert.NoError(t, err)

	db, err := config.ConnectProductCartOrderDB(cfg.DSN)
	assert.NoError(t, err)

	// _ = db.Migrator().DropTable(&model.Cart{}, &model.Order{}, &model.Product{})

	err = db.AutoMigrate(&model.Product{}) 
	assert.NoError(t, err)

	err = db.AutoMigrate(&model.Cart{})    
	assert.NoError(t, err)

	err = db.AutoMigrate(&model.Order{})   
	assert.NoError(t, err)

	testProductRepo = NewProductRepository(db)
	TestCartRepo = NewCartRepository(db)
	TestOrderRepo = NewOrderRepository(db)
}

func TestCreateProduct(t *testing.T) {
	TestConnectProductCartOrderDB(t)
	t.Run("PASS", func(t *testing.T) {
		input := model.Product{
			Name:   random.RandomString(6),
			Price:  999.99,
			ImageUrl: 	random.RandomString(30),
			Stock:  100,
			Detail: random.RandomString(30),
		}
		product, err := testProductRepo.CreateProduct(context.Background(), input)
		assert.NoError(t, err)
		assert.Equal(t, input.Name, product.Name)
		assert.Equal(t, input.Price, product.Price)
		assert.Equal(t, input.ImageUrl, product.ImageUrl)
		assert.Equal(t, input.Stock, product.Stock)
		assert.Equal(t, input.Detail, product.Detail)
		assert.NotNil(t, product.ProductID)
	})
}

func TestUpdateProductStock(t *testing.T) {
	TestConnectProductCartOrderDB(t)

	t.Run("PASS - Add stock", func(t *testing.T) {
		input := model.Product{
			Name:   random.RandomString(6),
			Price:  999.99,
			ImageUrl: 	random.RandomString(30),
			Stock:  100,
			Detail: random.RandomString(30),
		}
		product, err := testProductRepo.CreateProduct(context.Background(), input)
		assert.NoError(t, err)

		err = testProductRepo.UpdateProductStock(context.Background(), []StockAdjustment{
			{ProductID: product.ProductID, StockAmount: 16},
		})
		assert.NoError(t, err)

		updated, err := testProductRepo.GetProductById(context.Background(), product.ProductID)
		assert.NoError(t, err)
		assert.Equal(t, input.Stock + 16, updated.Stock)
		// fmt.Printf("stock : %v",input.Stock + 16)
		// fmt.Printf("last_stock : %v",updated)
	})
}