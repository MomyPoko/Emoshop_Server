package service

import (
	"context"
	"emoshop/pkg/pb"
	"fmt"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *userService) Login(ctx context.Context, email, password string) (*UserResponse, error) {
	if err := ValidateEmail(email); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	
	if err := ValidatePassword(password); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	
	user, err := s.db.FindUserByEmail(ctx, email)
	if err != nil {
		if strings.Contains(err.Error(), ErrMsgRecordNotFound) {
			return nil, status.Error(codes.NotFound, ErrMsgUserNotFound)
		}
		
		return nil, status.Errorf(codes.Internal, "%s: %v", ErrMsgDBFailed, err)
	}

	if err := VerifyPasswordHash(password, user.Password); err != nil {
		return nil, status.Error(codes.Unauthenticated, ErrMsgInvalidPassword)
	}

	token, err := s.tokenManager.CreateToken(user.Username, s.config.TokenDuration)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "fail to generate token: %v", err)
	}

	_, logErr := s.loggerClient.LogLoginTimestamp(ctx, &pb.LoginTimestamp{
	Username:  user.Username,
	})
	if logErr != nil {
		fmt.Printf("failed to log login timestamp: %v\n", logErr)
	} else {
		fmt.Printf("send to log login timestamp success")
	}

	return &UserResponse{
		User: *user,
		Token: token,
	}, nil
}

