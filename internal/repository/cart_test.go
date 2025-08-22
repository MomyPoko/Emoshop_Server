package repository

import (
	"context"
	"emoshop/internal/model"
	"emoshop/pkg/random"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestManageCartItem(t *testing.T) {
	TestConnectProductCartOrderDB(t) 

	username := random.RandomString(6)

	// create product
	product := model.Product{
		Name:   random.RandomString(6),
		Price:  500,
		ImageUrl:  random.RandomString(30),
		Stock:  20,
		Detail: random.RandomString(30),
	}
	products, err := testProductRepo.CreateProduct(context.Background(), product)
	assert.NoError(t, err)

	t.Run("Create new cart", func(t *testing.T) {
		cart := model.Cart{
			ProductID: products.ProductID,
			Username:  username,
			Qty:       2,
		}
		added, err := TestCartRepo.ManageCartItem(context.Background(), cart)
		assert.NoError(t, err)
		assert.Equal(t, cart.Qty, added.Qty)
		assert.Equal(t, cart.ProductID, added.ProductID)
		assert.Equal(t, cart.Username, added.Username)
		assert.NotNil(t, added.Product)
	})

	t.Run("Update existing cart", func(t *testing.T) {
		cart := model.Cart{
			ProductID: products.ProductID,
			Username:  username,
			Qty:       9,
		}
		updated, err := TestCartRepo.ManageCartItem(context.Background(), cart)
		assert.NoError(t, err)
		assert.Equal(t, uint32(11), updated.Qty)
	})
}

func TestDeleteCart(t *testing.T) {
	TestConnectProductCartOrderDB(t)

	username := random.RandomString(6)

	product, _ := testProductRepo.CreateProduct(context.Background(), model.Product{
		Name:   random.RandomString(6),
		Price:  999,
		Stock:  10,
		ImageUrl:  random.RandomString(30),
		Detail: random.RandomString(30),
	})

	created, _ := TestCartRepo.ManageCartItem(context.Background(), model.Cart{
		ProductID: product.ProductID,
		Qty:       4,
		Username:  username,
	})

	t.Run("PASS - Delete cart", func(t *testing.T) {
		err := TestCartRepo.DeleteCart(context.Background(), created.CartID)
		assert.NoError(t, err)

		carts, _ := TestCartRepo.GetCarts(context.Background(), username)
		for _, c := range carts {
			assert.NotEqual(t, created.CartID, c.CartID)
		}
	})
}

func TestDeleteCartAfterOrder(t *testing.T) {
	TestConnectProductCartOrderDB(t)

	username := random.RandomString(6)

	product := model.Product{
		Name:   random.RandomString(6),
		Price:  500,
		ImageUrl:  random.RandomString(30),
		Stock:  20,
		Detail: random.RandomString(30),
	}
	products, _ := testProductRepo.CreateProduct(context.Background(), product)

	// Add cart 
	_, _ = TestCartRepo.ManageCartItem(context.Background(), model.Cart{
		ProductID: products.ProductID,
		Qty:       4,
		Username:  username,
	})

	_, _ = TestCartRepo.ManageCartItem(context.Background(), model.Cart{
		ProductID: products.ProductID,
		Qty:       5,
		Username:  username,
	})

	t.Run("PASS - Delete all cart", func(t *testing.T) {
		err := TestCartRepo.DeleteCartAfterOrder(context.Background(), username)
		assert.NoError(t, err)

		// check empty cart
		carts, err := TestCartRepo.GetCarts(context.Background(), username)
		assert.NoError(t, err)
		assert.Empty(t, carts)
	})
}



