#!/bin/bash

set -e

echo "🚀 Order Service Go - Auto Setup & Run"
echo "========================================"

# Check if protoc is installed
if ! command -v protoc &> /dev/null; then
    echo "❌ protoc not found. Installing..."
    if [[ "$OSTYPE" == "darwin"* ]]; then
        brew install protobuf
    elif [[ "$OSTYPE" == "linux-gnu"* ]]; then
        sudo apt-get update && sudo apt-get install -y protobuf-compiler
    else
        echo "❌ Please install protoc manually"
        exit 1
    fi
fi

# Install dependencies
echo ""
echo "📦 Step 1: Installing Go dependencies..."
go mod download
go mod tidy

# Install protoc plugins
echo ""
echo "🔧 Step 2: Installing protoc plugins..."
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Add GOPATH/bin to PATH
export PATH="$PATH:$(go env GOPATH)/bin"

# Generate proto
echo ""
echo "🔨 Step 3: Generating protobuf code..."
protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    proto/order.proto
echo "✅ Proto files generated!"

# Check if PostgreSQL is running
echo ""
echo "🐘 Step 4: Checking PostgreSQL..."
if docker ps | grep -q postgres-order; then
    echo "✅ PostgreSQL is already running"
else
    echo "Starting PostgreSQL..."
    docker run --name postgres-order \
        -e POSTGRES_PASSWORD=postgres \
        -e POSTGRES_DB=orderdb \
        -p 5432:5432 -d postgres:15
    echo "⏳ Waiting for PostgreSQL to be ready..."
    sleep 5
    echo "✅ PostgreSQL is ready!"
fi

# Build
echo ""
echo "🔧 Step 5: Building application..."
go build -o bin/server cmd/server/main.go
echo "✅ Build complete!"

# Run
echo ""
echo "🎯 Step 6: Starting gRPC server..."
echo "========================================"
echo "Server will listen on: localhost:9090"
echo "Ready to receive requests from Java client!"
echo "========================================"
echo ""
./bin/server
