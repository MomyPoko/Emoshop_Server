package service

import (
	"context"
	"emoshop/internal/config"
	"emoshop/internal/model"
	"emoshop/pkg/mock"
	"emoshop/pkg/random"
	"errors"

	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLogin(t *testing.T) {
	ctx := context.Background()
	testMockDb := mock.NewUserRepositoryMock()
	mockDistributor := mock.NewMockTaskDistributor()
	mockActivityLog := &mock.MockActivityLogClient{}
	testService := NewUserService(testMockDb, config.UserConfig{}, mockDistributor, mockActivityLog)

	t.Run("PASS - Login success", func(t *testing.T) {		
		user := model.User{
			Email: random.RandomEmail(),
			Password: random.RandomString(6),
		}

		hashedPassword, _ := HashPassword(user.Password)
	
		testMockDb.On("FindUserByEmail", ctx, user.Email).Return(&model.User{
			Username: user.Username,
			Password: hashedPassword,
		}, nil)

		res, err := testService.Login(ctx, user.Email, user.Password)
		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.NotEmpty(t, res.Token)
		assert.NotEqual(t, user.Password, res.User.Password)
	})

	t.Run("Fail - User not found", func(t *testing.T) {
		email := "asdfghj@gmail.com"
		password := random.RandomString(8)

		testMockDb.On("FindUserByEmail", ctx, email).Return(&model.User{}, errors.New(ErrMsgRecordNotFound))
		
		res, err := testService.Login(ctx, email, password)
		assert.Error(t, err)
		assert.Nil(t, res)
		assert.Contains(t, err.Error(), ErrMsgUserNotFound)
	})


	t.Run("Fail - Password not match", func(t *testing.T) {
		inputpassword := random.RandomString(6)
		hashedPassword, _ := HashPassword("dbpassword")
	
		testMockDb.On("FindUserByEmail", ctx, "asdfgh@gmail.com").Return(&model.User{
			Email: "asdfgh@gmail.com",
			Password: hashedPassword,
		}, nil)

		res, err := testService.Login(ctx, "asdfgh@gmail.com", inputpassword)
		assert.Error(t, err)
		assert.Nil(t, res)
		assert.Contains(t, err.Error(), ErrMsgInvalidPassword)
	})

	t.Run("Fail - Invalid email", func(t *testing.T) {
		email := "invalid-email.com"
		password := random.RandomString(6)
		
		res, err := testService.Login(ctx, email, password)
		assert.Error(t, err)
		assert.Nil(t, res)
		assert.Contains(t, err.Error(), "invalid email format")
	})


	t.Run("Fail - Invalid password", func(t *testing.T) {
		email := "asdfgh@gmail.com"
		password := random.RandomString(3)
		
		res, err := testService.Login(ctx, email, password)
		assert.Error(t, err)
		assert.Nil(t, res)
		assert.Contains(t, err.Error(), "password must be at least 6 or at most 50 characters")
	})
}