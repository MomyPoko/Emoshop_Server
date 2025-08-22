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
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/joho/godotenv"
	"github.com/rs/cors"
	"google.golang.org/protobuf/encoding/protojson"
)

func main() {
	err := godotenv.Load("product_cart_order.env") // cd cmd/product_cart_order
	if err != nil {
		log.Fatalf("Error loading .env file")
	}

	// load config file
	cfg, err := config.LoadProductCartOrderConfig(".")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	} 

	db, err := config.ConnectProductCartOrderDB(cfg.DSN)
	if err != nil {
		log.Fatalf("fail to connect database: %v", err)
	}

	// create new schema
	// ถ้า service เดียวกันใช้เป็นการไล่ลำดับ
	// if err = db.AutoMigrate(&model.Product{}, &model.Cart{}, &model.Order{}); err != nil {
	// 	log.Fatalf("automigration fail: %v", err)
	// }
	for _, model := range []interface{}{&model.Product{}, &model.Cart{}, &model.Order{}} {
	if err := db.AutoMigrate(model); err != nil {
		log.Fatalf("automigration fail for %v: %v", model, err)
	}
}

	// Set up dependencies
	// Repository
	productRepo := repository.NewProductRepository(db)
	cartRepo := repository.NewCartRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	// Service
	productService := service.NewProductService(productRepo, cfg)
	cartService := service.NewCartService(cartRepo, cfg)
	orderService := service.NewOrderService(orderRepo, cfg)

	// Handler
	productHandler := handler.NewProductGrpcHandler(productService)
	cartHandler := handler.NewCartGrpcHandler(cartService, cfg)
	orderHandler := handler.NewOrderGrpcHandler(orderService, productService, cartService, cfg)

	// JSON options for gRPC-Gateway
	jsonOption := runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.JSONPb{
		MarshalOptions: protojson.MarshalOptions{UseProtoNames: true},
		UnmarshalOptions: protojson.UnmarshalOptions{DiscardUnknown: true},
	})

	// setup server
	grpcMux := runtime.NewServeMux(jsonOption)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	

	err = pb.RegisterProductServiceHandlerServer(ctx, grpcMux, productHandler)
	if err != nil {
		log.Fatalf("Failed to register gRPC product handler: %v", err)
	}

	err = pb.RegisterCartServiceHandlerServer(ctx, grpcMux, cartHandler)
	if err != nil {
		log.Fatalf("Failed to register gRPC cart handler: %v", err)
	}

	err = pb.RegisterOrderServiceHandlerServer(ctx, grpcMux, orderHandler)
	if err != nil {
		log.Fatalf("Failed to register gRPC order handler: %v", err)
	}

	// http
	mux := http.NewServeMux()
	mux.Handle("/", grpcMux)

	mux.HandleFunc("/product_cart_order/healthz", func(w http.ResponseWriter, req *http.Request) {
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
		log.Printf("Server started on %v", cfg.HttpServerAddress)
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