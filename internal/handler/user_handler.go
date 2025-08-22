package handler

import (
	"context"
	"emoshop/internal/model"
	"emoshop/internal/service"
	"emoshop/pkg/pb"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type userGrpcHandler struct {
	userService service.UserService
	pb.UnimplementedUserServiceServer
}

func NewUserGrpcHandler(userService service.UserService) *userGrpcHandler {
	return &userGrpcHandler{userService: userService}
}

func (h *userGrpcHandler) Register(ctx context.Context, req *pb.RegisterReq) (*pb.RegisterRes, error) {
	input := model.User{
		Username: req.GetUsername(),
		Email: req.GetEmail(),
		Password: req.GetPassword(),
	}

	res, err := h.userService.Register(ctx, input)
	if err != nil {
		return nil, err
	}

	return &pb.RegisterRes{
		UserData: &pb.User{
			UserId: res.User.UserID,
			Username: res.User.Username,
			Email: res.User.Email,
			CreatedAt: timestamppb.New(res.User.CreatedAt),
		},
		Token: res.Token,
	}, nil	
}

func (h *userGrpcHandler) Login(ctx context.Context, req *pb.LoginReq) (*pb.LoginRes,error) {
	res, err := h.userService.Login(ctx, req.GetEmail(), req.GetPassword())
	if err != nil {
		return nil, err
	}

	return &pb.LoginRes{
		UserData: &pb.User{
			UserId: res.User.UserID,
			Username: res.User.Username,
			Email: res.User.Email,
			CreatedAt: timestamppb.New(res.User.CreatedAt),
		},
		Token: res.Token,
	}, nil
}