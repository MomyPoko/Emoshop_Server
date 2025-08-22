package service

import (
	"context"
	"emoshop/internal/model"
	"emoshop/pkg/task"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *userService) Register(ctx context.Context, input model.User) (*UserResponse, error) {
	
	if err := ValidateEmail(input.Email); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := ValidateUsername(input.Username); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := ValidatePassword(input.Password); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	hashedPassword, err := HashPassword(input.Password)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to hash password: %v", err)
	}
	input.Password = hashedPassword

	user, err := s.db.Register(ctx, input)
	if err != nil {
		if strings.Contains(err.Error(), "23505") || strings.Contains(err.Error(), "duplicate") {
			if strings.Contains(err.Error(), "username") {
				return nil, status.Error(codes.AlreadyExists, "username already exists")
			}
			if strings.Contains(err.Error(), "email") {
				return nil, status.Error(codes.AlreadyExists, "email already exists")
			}
			return nil, status.Error(codes.AlreadyExists, "user already exists")
		}
		return nil, status.Errorf(codes.Internal, "Failed to create user: %v", err)
	}

	// time.hour เดี๋ยวแก้ไปใช้ config
	token, err := s.tokenManager.CreateToken(user.Username, s.config.TokenDuration)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to generate token: %v", err)
	} 	

	err = s.taskDistributor.DistributeSendWelcomeEmail(ctx, task.SendWelcomeEmailPayload{
		Username: user.Username,
		Email:    user.Email,
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to enqueue welcome email: %v", err)
	}

	return &UserResponse{
		User: *user,
		Token: token,
	}, nil
}