package mock

import (
	"context"
	"emoshop/pkg/task"

	"github.com/hibiken/asynq"
)

type MockTaskDistributor struct{}

func NewMockTaskDistributor() *MockTaskDistributor {
	return &MockTaskDistributor{}
}

func (m *MockTaskDistributor) DistributeSendWelcomeEmail(ctx context.Context, payload task.SendWelcomeEmailPayload, opts ...asynq.Option) error {
	
	return nil
}