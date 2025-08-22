package repository

import (
	"context"
	"emoshop/internal/config"
	"emoshop/internal/model"
	"emoshop/pkg/random"
	"testing"

	"github.com/stretchr/testify/assert"
)

var testUserRepo UserRepository

func TestConnectUserDB(t *testing.T) {
	cfg, err := config.LoadUserConfig("../../cmd/user")
	assert.NoError(t, err)

	db, err := config.ConnectUserDB(cfg.DSN)
	assert.NoError(t, err)

	err = db.AutoMigrate(&model.User{})
	assert.NoError(t, err)

	testUserRepo = NewUserRepository(db)
}

func TestRegisterUser(t *testing.T) {
	TestConnectUserDB(t)
	t.Run("PASS", func(t *testing.T) {
		input := model.User{
			Username: random.RandomString(6),
			Password: random.RandomString(6),
			Email:    random.RandomEmail(),
		}

		user, err := testUserRepo.Register(context.Background(), input)
		assert.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, input.Username, user.Username)
		assert.Equal(t, input.Email, user.Email)
	})

	t.Run("Fail - Email already exists", func(t *testing.T) {
		input := model.User{
			Username: random.RandomString(6),
			Password: random.RandomString(6),
			Email:    "user@example.com",
		}
		_, _ = testUserRepo.Register(context.Background(), input)

		input2 := model.User{
			Username: random.RandomString(6),
			Password: random.RandomString(6),
			Email:    "user@example.com", 
		}
		user, err := testUserRepo.Register(context.Background(), input2)
		assert.Error(t, err)
		assert.Nil(t, user)
	})

	t.Run("Fail - Username already exists", func(t *testing.T) {
		input := model.User{
			Username: "usernametest",
			Password: random.RandomString(6),
			Email:    random.RandomEmail(),
		}
		_, _ = testUserRepo.Register(context.Background(), input)

		input2 := model.User{
			Username: "usernametest",
			Password: random.RandomString(6),
			Email:    random.RandomEmail(), 
		}
		user, err := testUserRepo.Register(context.Background(), input2)
		assert.Error(t, err)
		assert.Nil(t, user)
	})
}

func TestFindUserByEmail(t *testing.T) {
	TestConnectUserDB(t)

	t.Run("Fail - Not found", func(t *testing.T) {
		user, err := testUserRepo.FindUserByEmail(context.Background(), "nouser@example.com")
		assert.Error(t, err)
		assert.Nil(t, user)
	})

	t.Run("Pass - Found", func(t *testing.T) {
		input := model.User{
			Username: random.RandomString(6),
			Password: random.RandomString(6),
			Email:    random.RandomEmail(),
		}
		_, _ = testUserRepo.Register(context.Background(), input)

		user, err := testUserRepo.FindUserByEmail(context.Background(), input.Email)
		assert.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, input.Email, user.Email)
	})
}