package main

import (
	"context"
	"emoshop/internal/config"
	"emoshop/pkg/mail"
	"emoshop/pkg/task"
	"log"
	"net/http"
	"os/signal"
	"syscall"

	"github.com/hibiken/asynq"
)

func main() {
	// load config file
	cfg, err := config.LoadBackgroundConfig(".")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	//redis task processor
	// create redis client option
	redisOpt := asynq.RedisClientOpt{
		Addr: cfg.RedisAddr,
	} 
	
	mailer := mail.NewSMTPEmailSender(
		cfg.EmailSender,
		cfg.EmailSenderPassword,
		cfg.EmailSenderName,
		cfg.SMTPAddress,
		cfg.SMTPHost,
	)

	processor := task.NewRedisTaskProcessor(redisOpt, mailer)

	// http
	http.HandleFunc("/background/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message":"hello redis send mail system"}`))
	})

	go func() {
		log.Printf("Server started on %v: ", cfg.HealthzAddr)
		if err := http.ListenAndServe(cfg.HealthzAddr, nil); err != nil && err != http.ErrServerClosed {
			log.Fatalf("failed to start healthcheck server: %v", err)
		}		
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// run server in goroutine
	go func ()  {
		if err := processor.Start(redisOpt.Addr); err != nil {
			log.Fatalf("failed to start task processor: %v", err)
		}
	}()
	
	<-ctx.Done()
	stop()
	processor.Shutdown()
}