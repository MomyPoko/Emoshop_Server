package service

import (
	"context"
	"emoshop/internal/config"
	"emoshop/internal/model"
	"emoshop/pkg/mock"
	"emoshop/pkg/random"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRegister(t *testing.T) {
	ctx := context.Background()
	testMockDb := mock.NewUserRepositoryMock()
	mockDistributor := mock.NewMockTaskDistributor()
	mockActivityLog := &mock.MockActivityLogClient{}
	testService := NewUserService(testMockDb, config.UserConfig{}, mockDistributor, mockActivityLog)

	t.Run("PASS - Register fixed username", func(t *testing.T) {
		user := model.User{
			Username: "asdfgh",
			Email: random.RandomEmail(),
			Password: random.RandomString(6),
		}

		res, err := testService.Register(ctx, user)
		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.NotNil(t, res.User.UserID)
		assert.NotEmpty(t, res.Token)
		assert.Equal(t, res.User.Email, user.Email)
		assert.Equal(t, res.User.Username, user.Username)
		assert.NotEqual(t, res.User.Password, user.Password)
	})

	t.Run("Fail - Username already exists", func(t *testing.T) {
		user := model.User{
			Username: "usernametest",
			Email: random.RandomEmail(),
			Password: random.RandomString(6),
		}

		res, err := testService.Register(ctx, user)
		assert.Error(t, err)
		assert.Nil(t, res)
		assert.Contains(t, err.Error(), "username already exists")
	})

	t.Run("Fail - Email already exists", func(t *testing.T) {
		user := model.User{
			Username: "hgfdsa",
			Email: "emailtest@gmail.com",
			Password: random.RandomString(6),
		}

		res, err := testService.Register(ctx, user)
		assert.Error(t, err)
		assert.Nil(t, res)
		assert.Contains(t, err.Error(), "email already exists")
	})

	t.Run("Fail - Invalid username", func(t *testing.T) {
		user := model.User{
			Username: "Nanome_11",
			Email: random.RandomEmail(),
			Password: random.RandomString(6),
		}

		res, err := testService.Register(ctx, user)
		assert.Error(t, err)
		assert.Nil(t, res)
		assert.Contains(t, err.Error(), "username must contain only lowercase letters, numbers or underscore")
	})

	t.Run("Fail - Invalid email", func(t *testing.T) {
		user := model.User{
			Username: "nanome11",
			Email: random.RandomString(8),
			Password: random.RandomString(6),
		}

		res, err := testService.Register(ctx, user)
		assert.Error(t, err)
		assert.Nil(t, res)
		assert.Contains(t, err.Error(), "invalid email format")
	})

	t.Run("Fail - Invalid password", func(t *testing.T) {
		user := model.User{
			Username: "nanome11",
			Email: random.RandomEmail(),
			Password: random.RandomString(4),
		}

		res, err := testService.Register(ctx, user)
		assert.Error(t, err)
		assert.Nil(t, res)
		assert.Contains(t, err.Error(), "password must be at least 6 or at most 50 characters")
	})
}