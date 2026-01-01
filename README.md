# Order Service Go - gRPC Server

Service nhận order từ Java client qua gRPC và lưu vào PostgreSQL.

## 📋 Yêu cầu

- Go 1.21+
- Docker (cho PostgreSQL)
- protoc compiler (sẽ tự động cài nếu dùng run.sh)

## 🚀 Cách chạy nhanh

### Cách 1: Tự động (khuyến nghị)

```bash
chmod +x run.sh
./run.sh
```

### Cách 2: Dùng Makefile

```bash
# 1. Install dependencies và generate proto
make all

# 2. Start PostgreSQL
make docker-up

# 3. Run server
make run
```

### Cách 3: Thủ công từng bước

```bash
# 1. Install dependencies
go mod download
go mod tidy

# 2. Install protoc plugins
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# 3. Generate proto
protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    proto/order.proto

# 4. Start PostgreSQL
docker run --name postgres-order \
    -e POSTGRES_PASSWORD=postgres \
    -e POSTGRES_DB=orderdb \
    -p 5432:5432 -d postgres:15

# 5. Run server
go run cmd/server/main.go
```

## 🧪 Test

### Cài grpcurl (nếu chưa có)

```bash
# macOS
brew install grpcurl

# Linux
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest
```

### Test CreateOrder

```bash
make test-create

# Hoặc
grpcurl -plaintext -d '{
  "customer_name": "Nam",
  "customer_email": "nam@example.com",
  "shipping_address": "Hanoi"
}' localhost:9090 orderservice.OrderService/CreateOrder
```

### Test GetOrder

```bash
make test-get

# Hoặc
grpcurl -plaintext -d '{"id": 1}' localhost:9090 orderservice.OrderService/GetOrder
```

## 📁 Cấu trúc project

```
order-service-go/
├── proto/                    # Protocol Buffers definitions
│   └── order.proto
├── cmd/
│   └── server/
│       └── main.go          # Main application
├── internal/
│   ├── config/              # Configuration
│   │   └── config.go
│   ├── database/            # Database connection
│   │   └── postgres.go
│   ├── model/               # Data models
│   │   └── order.go
│   ├── repository/          # Data access layer
│   │   └── order_repository.go
│   └── service/             # gRPC service implementation
│       └── order_service.go
├── bin/                     # Compiled binaries (generated)
├── go.mod                   # Go module file
├── .env                     # Environment variables
├── Makefile                 # Build automation
├── run.sh                   # Auto setup script
└── README.md
```

## 🔌 gRPC Endpoints

### CreateOrder
- **Input**: `CreateEventOrderRequest`
  - `customer_name`: string
  - `customer_email`: string
  - `shipping_address`: string
- **Output**: `OrderEventResponse`

### GetOrder
- **Input**: `GetOrderEventRequest`
  - `id`: int64
- **Output**: `OrderEventResponse`

## 🌐 Ports

- **gRPC Server**: 9090
- **PostgreSQL**: 5432

## 🔧 Configuration

Sửa file `.env` để thay đổi cấu hình:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=orderdb
DB_SSLMODE=disable

GRPC_PORT=9090
```

## 📊 Database Schema

```sql
CREATE TABLE orders (
    id SERIAL PRIMARY KEY,
    customer_name VARCHAR(255) NOT NULL,
    customer_email VARCHAR(255) NOT NULL,
    shipping_address TEXT NOT NULL,
    total_amount DECIMAL(10, 2) DEFAULT 0,
    status VARCHAR(50) DEFAULT 'PENDING',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## 🔗 Kết nối với Java Client

Java client sẽ gọi service như sau:

```java
// Tạo channel
ManagedChannel channel = ManagedChannelBuilder
    .forAddress("localhost", 9090)
    .usePlaintext()
    .build();

// Tạo stub
OrderServiceGrpc.OrderServiceBlockingStub stub = 
    OrderServiceGrpc.newBlockingStub(channel);

// Tạo request
CreateEventOrderRequest request = CreateEventOrderRequest.newBuilder()
    .setCustomerName("Nam")
    .setCustomerEmail("nam@example.com")
    .setShippingAddress("Hanoi")
    .build();

// Gọi service
OrderEventResponse response = stub.createOrder(request);
System.out.println("Order ID: " + response.getId());
```

## 🛠 Các lệnh hữu ích

```bash
# Clean project
make clean

# Stop PostgreSQL
make docker-down

# Rebuild all
make clean && make all

# View logs
docker logs -f postgres-order
```

## ❓ Troubleshooting

### Lỗi "protoc not found"
```bash
# macOS
brew install protobuf

# Linux
sudo apt-get install protobuf-compiler
```

### Lỗi "protoc-gen-go not found"
```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Thêm vào PATH
export PATH="$PATH:$(go env GOPATH)/bin"
```

### PostgreSQL không start
```bash
# Stop container cũ
docker stop postgres-order
docker rm postgres-order

# Start lại
make docker-up
```

## 📝 License

MIT
