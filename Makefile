.PHONY: all proto deps build run clean docker-up docker-down test-create test-get

all: deps proto build

# Install dependencies
deps:
	@echo "📦 Installing dependencies..."
	go mod download
	go mod tidy
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Generate protobuf code
proto:
	@echo "🔨 Generating protobuf code..."
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/order.proto
	@echo "✅ Proto files generated!"

# Build the server
build:
	@echo "🔧 Building server..."
	go build -o bin/server cmd/server/main.go
	@echo "✅ Build complete!"

# Run the server
run:
	@echo "🚀 Starting server..."
	go run cmd/server/main.go

# Start PostgreSQL with Docker
docker-up:
	@echo "🐘 Starting PostgreSQL..."
	docker run --name postgres-order_event \
		-e POSTGRES_PASSWORD=postgres \
		-e POSTGRES_DB=orderdb \
		-p 5432:5432 -d postgres:15
	@echo "⏳ Waiting for PostgreSQL to be ready..."
	@sleep 3
	@echo "✅ PostgreSQL is ready!"

# Stop and remove PostgreSQL container
docker-down:
	@echo "🛑 Stopping PostgreSQL..."
	docker stop postgres-order || true
	docker rm postgres-order || true

# Test CreateOrder
test-create:
	@echo "🧪 Testing CreateOrder..."
	grpcurl -plaintext -d '{"customer_name": "Nam", "customer_email": "nam@example.com", "shipping_address": "Hanoi"}' \
		localhost:9090 orderservice.OrderService/CreateOrder

# Test GetOrder
test-get:
	@echo "🧪 Testing GetOrder..."
	grpcurl -plaintext -d '{"id": 1}' localhost:9090 orderservice.OrderService/GetOrder

# Clean generated files
clean:
	@echo "🧹 Cleaning..."
	rm -rf bin/
	rm -f proto/*.pb.go
	@echo "✅ Clean complete!"
