package task

import (
	"context"
	"emoshop/pkg/mail"
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"
	"github.com/rs/zerolog/log"
)

type TaskProcessor interface {
	Start(addr string) error
	Shutdown()
	ProcessTaskSendWelcomeMail(ctx context.Context, task *asynq.Task) error
}

type redisTaskProcessor struct {
	server *asynq.Server
	mailer mail.EmailSender
}

func NewRedisTaskProcessor(redisOpt asynq.RedisClientOpt, mail mail.EmailSender) TaskProcessor {
	server := asynq.NewServer(redisOpt ,asynq.Config{
		Queues: map[string]int{
			"critical":	6,
			"default": 	3,
			"low": 		1,
		},

		ErrorHandler: asynq.ErrorHandlerFunc(func(ctx context.Context, task *asynq.Task, err error) {
			log.Error().Err(err).Str("type", task.Type()).
				Bytes("payload",task.Payload()).Msg("process task failed")
		}),
	})
	return &redisTaskProcessor{
		server: server,
		mailer: mail,
	}
}

func (r *redisTaskProcessor) ProcessTaskSendWelcomeMail(ctx context.Context, task *asynq.Task) error {
	var payload SendWelcomeEmailPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %v", err)
	}

	to := payload.Email
	subject := "Welcome to E-Mo Shop!"
	content := fmt.Sprintf(`
	<!DOCTYPE html>
	<html>
		<head>
  			<meta charset="UTF-8">
		</head>
		<body>
  			<h2>Hello %s !</h2>
  			<p>Thank you for signing up <strong>E-Mo Shop</strong> platform.</p>
			<p>I hope you enjoy your experience.</p>
			<p>Best regards,<br> E-Mo Shop</p>
		</body>
	</html>
	`, payload.Username)

	if err := r.mailer.SendEmail(to, subject, content); err != nil {
		return fmt.Errorf("failed to send welcome email: %w", err)
	}

	log.Info(). 
		Str("type", task.Type()). 
		Str("email", payload.Email).
		Bytes("payload", task.Payload()).
		Msg("welcome email sent successfully")
	return nil
}

func (r *redisTaskProcessor) Start(addr string)	error  {
	mux := asynq.NewServeMux()
	mux.HandleFunc(TaskSendWelcomeEmail, r.ProcessTaskSendWelcomeMail)

	log.Info().Msgf("start redis server at %v", addr)
	
	return r.server.Run(mux)
}

func (r *redisTaskProcessor) Shutdown() {

	fmt.Println("shutting down gracefully")
	
	r.server.Shutdown()
}