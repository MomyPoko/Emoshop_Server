package mock

import (
	"context"
	"emoshop/pkg/pb"

	"google.golang.org/grpc"
)

type MockActivityLogClient struct {
	pb.UnimplementedActivityLogServiceServer
}

func (m *MockActivityLogClient) LogLoginTimestamp(ctx context.Context, pb *pb.LoginTimestamp, opts ...grpc.CallOption) (*pb.LoginTimestamp, error) {
	return pb, nil 
}