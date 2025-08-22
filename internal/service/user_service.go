package service

import (
	"context"
	"emoshop/internal/config"
	"emoshop/internal/model"
	"emoshop/internal/repository"
	"emoshop/pkg/pb"
	"emoshop/pkg/task"
)

type UserResponse struct {
	User  model.User
	Token string
}

type UserService interface {
	Register(ctx context.Context, input model.User) (*UserResponse, error)
	Login(ctx context.Context, email, password string) (*UserResponse, error)
}

type userService struct {
	db 				repository.UserRepository
	tokenManager 	TokenManager
	config			config.UserConfig
	taskDistributor task.TaskDistributor
	loggerClient    pb.ActivityLogServiceClient
}

func NewUserService(db repository.UserRepository, config config.UserConfig, taskDistributor task.TaskDistributor, loggerClient pb.ActivityLogServiceClient) UserService {

	tokenManager := NewTokenManager(config.SecretKey)
	return &userService{
		db:			  db,
		config:		  config,	
		tokenManager: tokenManager,
		taskDistributor: taskDistributor,
		loggerClient:    loggerClient,
	}
}