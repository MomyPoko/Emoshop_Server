package task

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"
)

const (
	TaskSendWelcomeEmail = "task:send_welcome_email"
)

type TaskDistributor interface {
	DistributeSendWelcomeEmail(ctx context.Context, payload SendWelcomeEmailPayload, opts ...asynq.Option) error
}

type redisTaskDistributor struct {
	client *asynq.Client
}

type SendWelcomeEmailPayload struct {
	Username string `json:"username"`
	Email    string `json:"email"`
}

func NewRedisTaskDistributor(redisOpt asynq.RedisClientOpt) TaskDistributor {
	client := asynq.NewClient(redisOpt)

	return &redisTaskDistributor{client: client}
}

func (d *redisTaskDistributor) DistributeSendWelcomeEmail(ctx context.Context, payload SendWelcomeEmailPayload, opts ...asynq.Option) error {
	payloaded, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to task payload: %v", err)
	}

	task := asynq.NewTask(TaskSendWelcomeEmail, payloaded, opts...)

	_, err = d.client.EnqueueContext(ctx, task, opts...)
	if err != nil {
		return fmt.Errorf("failed to enqueue task: %v", err)
	}

	return nil
}