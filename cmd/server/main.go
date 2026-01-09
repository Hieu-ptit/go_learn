package config

import (
	"context"
	"database/sql"
	"log"
	"net"
	"net/http"
	"order-service-go/internal/config"
	"order-service-go/internal/delivery"
	_ "order-service-go/internal/delivery"
	"order-service-go/internal/usecase"
	"os"
	"os/signal"
	"syscall"
	"time"

	"order-service-go/internal/database"
	"order-service-go/internal/repository"
	"order-service-go/internal/service"
	pb "order-service-go/proto"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string
	GRPCPort   string
}

func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using environment variables")
	}

	return &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "orderdb"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),
		GRPCPort:   getEnv("GRPC_PORT", "9090"),
	}
}

func main() {
	log.Println("🚀 Starting Order Service with Customer Management...")

	// Load config (sử dụng config hiện có)
	cfg := config.LoadConfig()

	// Kết nối database
	db, err := database.NewPostgresDB(cfg)
	if err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
	}
	defer func(db *sql.DB) {
		if err := db.Close(); err != nil {
			log.Printf("⚠️ Error closing database: %v", err)
		}
	}(db)

	log.Println("✅ Database connected successfully")

	// Tạo bảng Customer nếu chưa có
	if err := createCustomerTable(db); err != nil {
		log.Fatalf("❌ Failed to create customer table: %v", err)
	}

	// ============ Setup Order Service (gRPC) ============
	// Khởi tạo Order repository và service
	orderRepo := repository.NewOrderRepository(db)
	orderService := service.NewOrderServiceServer(orderRepo)

	// Tạo gRPC server
	grpcServer := grpc.NewServer()
	pb.RegisterOrderServiceServer(grpcServer, orderService)

	// Enable reflection (để dùng grpcurl test)
	reflection.Register(grpcServer)

	// ============ Setup Customer Service (HTTP/REST) ============
	// Khởi tạo Customer repository, use case, và handler
	customerRepository := repository.NewPostgresCustomerRepository(db)

	// Context timeout 2 seconds cho customer operations
	contextTimeout := 2 * time.Second
	customerUseCaseInstance := usecase.NewCustomerUseCase(
		customerRepository,
		contextTimeout,
	)
	customerHandler := delivery.NewCustomerHandler(customerUseCaseInstance)

	// Setup Gin router
	gin.SetMode(gin.ReleaseMode) // Production mode
	router := gin.Default()

	// Add middleware
	router.Use(gin.Recovery())
	router.Use(gin.Logger())

	// Setup Customer routes
	delivery.SetupRoutes(router, customerHandler)

	// Lấy HTTP port từ env hoặc dùng mặc định 8080
	httpPort := getEnv("HTTP_PORT", "8080")

	// Tạo HTTP server cho Customer Service
	httpServer := &http.Server{
		Addr:         ":" + httpPort,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// ============ Start Services ============
	// Channel để nhận tín hiệu shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Start gRPC server trong goroutine
	go func() {
		lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
		if err != nil {
			log.Fatalf("❌ Failed to listen gRPC: %v", err)
		}

		log.Printf("🎯 gRPC Order Service is running on port %s...", cfg.GRPCPort)
		log.Printf("📝 Waiting for Order requests from Java client via Kafka...")

		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("❌ Failed to serve gRPC: %v", err)
		}
	}()

	// Start HTTP server trong goroutine
	go func() {
		log.Printf("🌐 HTTP Customer Service is running on port %s...", httpPort)
		log.Printf("📋 Customer API available at http://localhost:%s/api/v1/customers", httpPort)
		log.Printf("💊 Health check at http://localhost:%s/health", httpPort)

		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("❌ Failed to start HTTP server: %v", err)
		}
	}()

	log.Println("✅ All services started successfully!")
	log.Println("📊 Services running:")
	log.Printf("   - Order Service (gRPC): localhost:%s", cfg.GRPCPort)
	log.Printf("   - Customer Service (HTTP): localhost:%s", httpPort)
	log.Println("")
	log.Println("📖 API Endpoints:")
	log.Printf("   POST   http://localhost:%s/api/v1/customers     - Create customer", httpPort)
	log.Printf("   GET    http://localhost:%s/api/v1/customers     - List customers", httpPort)
	log.Printf("   GET    http://localhost:%s/api/v1/customers/:id - Get customer", httpPort)
	log.Printf("   PUT    http://localhost:%s/api/v1/customers/:id - Update customer", httpPort)
	log.Printf("   DELETE http://localhost:%s/api/v1/customers/:id - Delete customer", httpPort)

	// Chờ tín hiệu shutdown
	<-quit
	log.Println("🛑 Shutting down services...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Shutdown HTTP server
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("⚠️ HTTP server forced to shutdown: %v", err)
	}

	// Shutdown gRPC server
	grpcServer.GracefulStop()

	log.Println("✅ Services shut down properly")
}

// createCustomerTable tạo bảng customers nếu chưa tồn tại
func createCustomerTable(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS customers (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		email VARCHAR(255) NOT NULL UNIQUE,
		phone VARCHAR(50),
		address TEXT,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_customers_email ON customers(email);
	CREATE INDEX IF NOT EXISTS idx_customers_created_at ON customers(created_at DESC);
	`

	_, err := db.Exec(query)
	if err != nil {
		return err
	}

	log.Println("✅ Customer table created/verified successfully")
	return nil
}

// getEnv helper function để lấy env variable với default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
