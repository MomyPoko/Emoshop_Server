package repository

import (
	"context"
	"emoshop/internal/model"
	"emoshop/pkg/random"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateConfirmOrder(t *testing.T) {
	TestConnectProductCartOrderDB(t)

	t.Run("PASS - Create order from carts and delete carts", func(t *testing.T) {
		username := random.RandomString(6)

		// create product
		product1, _ := testProductRepo.CreateProduct(context.Background(), model.Product{
			Name:   random.RandomString(6),
			Price:  100,
			ImageUrl:  random.RandomString(30),
			Stock:  50,
			Detail: random.RandomString(30),
		})
		product2, _ := testProductRepo.CreateProduct(context.Background(), model.Product{
			Name:   random.RandomString(6),
			Price:  200,
			ImageUrl:  random.RandomString(30),
			Stock:  30,
			Detail: random.RandomString(30),
		})

		// create new cart
		_, _ = TestCartRepo.ManageCartItem(context.Background(), model.Cart{
			Username:  username,
			ProductID: product1.ProductID,
			Qty:       2,
		})
		_, _ = TestCartRepo.ManageCartItem(context.Background(), model.Cart{
			Username:  username,
			ProductID: product2.ProductID,
			Qty:       3,
		})

		// create order & delete cart
		input := []model.Order{
			{ProductID: product1.ProductID, Qty: 2, Username: username},
			{ProductID: product2.ProductID, Qty: 3, Username: username},
		}

		result, err := TestOrderRepo.CreateConfirmOrder(context.Background(), input)
		assert.NoError(t, err)
		assert.Equal(t, product1.ProductID, result[0].ProductID)
		assert.Equal(t, product2.ProductID, result[1].ProductID)
		assert.NotNil(t, result[0].Product.Name)

		// fmt.Printf("input : %v", result[1])
		// fmt.Printf("product1 : %v , %v", product1.ProductID , result[1].ProductID)
		// fmt.Printf("product2 : %v , %v", product2.ProductID, result[0].ProductID)

		// check cart
		// carts, err := TestCartRepo.GetCarts(context.Background(), username)
		// assert.NoError(t, err)
		// assert.Empty(t, carts)
	})
}