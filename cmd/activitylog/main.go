package main

import (
	"emoshop/internal/config"
	"emoshop/internal/handler"
	"emoshop/internal/repository"
	"emoshop/internal/service"
	"emoshop/pkg/pb"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	err := godotenv.Load("activitylog.env") // cd cmd/product_cart_order
	if err != nil {
		log.Fatalf("Error loading .env file")
	}

	// load config file
	cfg, err := config.LoadActivityLogConfig(".")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	db, err := config.ConnectActivityLogDB(cfg.DSN)
	if err != nil {
		log.Fatalf("fail to connect database: %v", err)
	}
	fmt.Println("Connected to MongoDB")

	// Set up dependencies
	activityLogRepo := repository.NewActivityLogRepository(db)
	activityLogService := service.NewActivityLogService(activityLogRepo, cfg)
	activityLogHandler := handler.NewActivityLogGrpcHandler(activityLogService)

	// setup server
	grpcServer := grpc.NewServer()
	pb.RegisterActivityLogServiceServer(grpcServer, activityLogHandler)
	reflection.Register(grpcServer)

	lis, err := net.Listen("tcp", cfg.HttpServerAddress)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", cfg.HttpServerAddress, err)
	}

	// Graceful shutdown 
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("activity_log gRPC server running at %s", cfg.HttpServerAddress)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("failed to serve gRPC: %v", err)
		}
	}()

	<-stop
	log.Println("shutting down gRPC server...")
	grpcServer.GracefulStop()
	log.Println("server gracefully stopped")
}