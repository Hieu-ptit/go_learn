package main

import (
	"database/sql"
	"log"
	"net"
	"order-service-go/internal/config"
	"order-service-go/internal/database"
	"order-service-go/internal/repository"
	"order-service-go/internal/service"
	pb "order-service-go/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	log.Println("🚀 Starting Order Service...")

	// Load config
	cfg := config.LoadConfig()

	// Kết nối database
	db, err := database.NewPostgresDB(cfg)
	if err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
	}
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {

		}
	}(db)

	// Khởi tạo repository và service
	orderRepo := repository.NewOrderRepository(db)
	orderService := service.NewOrderServiceServer(orderRepo)

	// Tạo gRPC server
	grpcServer := grpc.NewServer()
	pb.RegisterOrderServiceServer(grpcServer, orderService)

	// Enable reflection (để dùng grpcurl test)
	reflection.Register(grpcServer)

	// Lắng nghe port
	lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		log.Fatalf("❌ Failed to listen: %v", err)
	}

	log.Printf("🎯 gRPC server is running on port %s...", cfg.GRPCPort)
	log.Printf("📝 Waiting for requests from Java client via Kafka...")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("❌ Failed to serve: %v", err)
	}
}
