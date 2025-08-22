package handler

import (
	"context"
	"emoshop/internal/model"
	"emoshop/internal/service"
	"emoshop/pkg/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type activityLogGrpcHandler struct {
	activityLogService service.ActivityLogService
	pb.ActivityLogServiceServer
}

func NewActivityLogGrpcHandler(activityLogService service.ActivityLogService) *activityLogGrpcHandler {
	return &activityLogGrpcHandler{activityLogService: activityLogService}
}

func (h *activityLogGrpcHandler) LogLoginTimestamp(ctx context.Context, req *pb.LoginTimestamp) (*pb.LoginTimestamp, error) {
	res, err := h.activityLogService.InsertLog(ctx, model.ActivityLog{
		Username: req.GetUsername(),
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to insert login timestamp: %v", err)
	}

	return &pb.LoginTimestamp{
		Username:   res.Username,
		LoginTime:  timestamppb.New(res.LoginTime),
	}, nil
}