package main

import (
	"context"
	"emoshop/internal/config"
	"emoshop/internal/handler"
	"emoshop/internal/model"
	"emoshop/internal/repository"
	"emoshop/internal/service"
	"emoshop/pkg/middleware"
	"emoshop/pkg/pb"

	"emoshop/pkg/task"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/hibiken/asynq"
	"github.com/joho/godotenv"
	"github.com/rs/cors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/encoding/protojson"
)

func main() {
	err := godotenv.Load("user.env") // ถ้าอยู่ใน current folder
	if err != nil {
		log.Fatalf("Error loading .env file")
	}

	// load config file
	cfg, err := config.LoadUserConfig(".")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	} 

	db, err := config.ConnectUserDB(cfg.DSN)
	if err != nil {
		log.Fatalf("fail to connect database: %v", err)
	}
	
	// create new schema
	if err = db.AutoMigrate(&model.User{}); err != nil {
		log.Fatalf("automigration fail: %v", err)
	}

	// Set up dependencies
	redisOpt := asynq.RedisClientOpt{
		Addr: cfg.RedisAddr,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	loggerConnect, err := grpc.NewClient(cfg.GrpcLoggerServerAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("cannot connect to activity_log service: %v", err)
	}
	defer loggerConnect.Close()

	loggerClient := pb.NewActivityLogServiceClient(loggerConnect)

	distributor := task.NewRedisTaskDistributor(redisOpt)

	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo, cfg, distributor, loggerClient)
	userHandler := handler.NewUserGrpcHandler(userService)

	// JSON options for gRPC-Gateway
	jsonOption := runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.JSONPb{
		MarshalOptions: protojson.MarshalOptions{UseProtoNames: true},
		UnmarshalOptions: protojson.UnmarshalOptions{DiscardUnknown: true},
	})

	// setup server
	grpcMux := runtime.NewServeMux(jsonOption)
	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()

	err = pb.RegisterUserServiceHandlerServer(ctx, grpcMux, userHandler)
	if err != nil {
		log.Fatalf("Failed to register gRPC handler: %v", err)
	}

	// http
	mux := http.NewServeMux()
	mux.Handle("/", grpcMux)

	mux.HandleFunc("/user/healthz", func(w http.ResponseWriter, req *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message":"hello world"}`))
	})

	corsHandler := cors.New(cors.Options{
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	}).Handler(mux)

	handler := middleware.HttpLogger(corsHandler)

	// create http Server
	srv := &http.Server{
		Addr:    cfg.HttpServerAddress,
		Handler: handler,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// run server in goroutine
	go func() {
		log.Printf("Server started on %v: ", cfg.HttpServerAddress)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Error: %v", err)
		}		
	}()
	<-ctx.Done()
	stop()
	fmt.Println("shutting down gracefully")

	// context for graceful shutdown
	timeoutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(timeoutCtx); err != nil {
		fmt.Println(err)
	}
}