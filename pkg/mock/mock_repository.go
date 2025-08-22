package mock

import (
	"context"
	"emoshop/internal/model"
	"errors"

	"github.com/stretchr/testify/mock"
)

type MockUserRepository struct {
	mock.Mock
}

func NewUserRepositoryMock() *MockUserRepository {
	return &MockUserRepository{}
}

func (m *MockUserRepository) Register(ctx context.Context, user model.User) (*model.User, error) {	
	if user.Username == "asdfgh" {
		return &user, nil
	}

	if user.Username == "usernametest" {
		return nil, errors.New("username already exists")
	}

	if user.Email == "emailtest@gmail.com" {
		return nil, errors.New("email already exists")
	}

	return nil, errors.New("unexpected input")
}

func (m *MockUserRepository) FindUserByEmail(ctx context.Context, email string) (*model.User, error) {
	args := m.Called(ctx, email)
	return args.Get(0).(*model.User), args.Error(1)
}