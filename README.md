# Golang gRPC Metadata Service với ELK Stack

Một gRPC metadata service được xây dựng bằng Go với tích hợp ELK Stack (Elasticsearch, Logstash, Kibana) để centralized logging và monitoring. Service hỗ trợ cross-service communication và metadata aggregation.

## 🚀 Tính năng chính

- **gRPC Metadata Service** với Protocol Buffers
- **Cross-Service Communication** - gọi metadata từ các service khác
- **ELK Stack Integration** cho centralized logging
- **Structured Logging** với Logrus và Logstash hook
- **Memory Storage** cho metadata caching
- **Docker & Docker Compose** setup
- **Graceful Shutdown** handling
- **Real-time log monitoring** với Kibana
- **Health monitoring** và error tracking

## 📁 Cấu trúc project

```
golang-elk-project/
├── cmd/
│   ├── grpc-server/
│   │   └── main.go                    # gRPC server chính
│   ├── test-client/
│   │   └── main.go                    # Test client
│   └── test-cross-service/
│       └── main.go                    # Cross-service test
├── api/
│   └── grpc/
│       └── metadata_server.go         # gRPC service implementation
├── pkg/
│   ├── logger/
│   │   └── elk_logger.go              # ELK logger với Logstash hook
│   ├── middleware/
│   │   └── logging.go                 # gRPC logging middleware
│   ├── storage/
│   │   └── memory_storage.go          # In-memory metadata storage
│   ├── models/
│   │   └── metadata.go                # Data models
│   └── client/
│       └── metadata_client.go         # gRPC client cho cross-service
├── pb/
│   └── metadata_service.pb.go         # Generated protobuf code
├── proto/
│   └── metadata_service.proto         # Protobuf definitions
├── elk/
│   ├── docker-compose.yml             # ELK stack setup
│   ├── logstash/
│   │   ├── config/
│   │   │   └── logstash.yml          # Logstash configuration
│   │   └── pipeline/
│   │       └── logstash.conf         # Log processing pipeline
│   └── start.sh                       # ELK startup script
├── scripts/
│   └── run-services.sh                # Multi-service runner
├── docker-compose.yml                 # Full stack với Go app
├── Dockerfile                         # Go app container
├── go.mod                            # Go dependencies
├── CROSS_SERVICE_GUIDE.md            # Cross-service usage guide
└── README.md                         # Documentation
```

## 🛠️ Setup & Installation

### Prerequisites
- Docker & Docker Compose
- Go 1.23+ (cho local development)
- Protocol Buffers compiler (protoc) (nếu cần generate lại protobuf)

### 1. Clone & Setup
```bash
# Clone project
git clone <repository-url>
cd golang-elk-project

# Download Go dependencies
go mod tidy
```

### 2. Start ELK Stack + gRPC Service

#### Option A: Full Stack với Docker
```bash
# Start tất cả services (ELK + gRPC server)
docker-compose up -d

# Check services status
docker-compose ps

# View logs
docker-compose logs -f golang-app
docker-compose logs -f logstash
```

#### Option B: ELK Stack riêng + Local gRPC
```bash
# Start chỉ ELK stack
cd elk/
docker-compose up -d

# Chạy gRPC server locally
cd ..
go run cmd/grpc-server/main.go
```

### 3. Access URLs
- **gRPC Server**: `localhost:50051`
- **Elasticsearch**: http://localhost:9200
- **Kibana**: http://localhost:5601

## �� gRPC API Methods

### Metadata Operations
```bash
# Set metadata
grpcurl -plaintext -d '{"key": "user_preference", "value": "dark_mode", "metadata": {"user_id": "123"}}' \
  localhost:50051 metadata.MetadataService/SetMetadata

# Get metadata
grpcurl -plaintext -d '{"key": "user_preference"}' \
  localhost:50051 metadata.MetadataService/GetMetadata

# List all metadata
grpcurl -plaintext localhost:50051 metadata.MetadataService/ListMetadata

# Delete metadata
grpcurl -plaintext -d '{"key": "user_preference"}' \
  localhost:50051 metadata.MetadataService/DeleteMetadata
```

### Cross-Service Operations
```bash
# Get available services
grpcurl -plaintext localhost:50051 metadata.MetadataService/GetAvailableServices

# Get metadata from external service
grpcurl -plaintext -d '{"service_name": "auth-service", "key": "user_roles"}' \
  localhost:50051 metadata.MetadataService/GetExternalMetadata

# Aggregate metadata from multiple services
grpcurl -plaintext -d '{"services": ["auth-service", "user-service"], "key": "user_info"}' \
  localhost:50051 metadata.MetadataService/AggregateMetadata
```

### Health Check
```bash
# Health check
grpcurl -plaintext localhost:50051 grpc.health.v1.Health/Check
```

## 🔧 Cross-Service Configuration

### Environment Variables
```bash
# gRPC Server
export GRPC_PORT=50051
export SERVICE_NAME=golang-elk-project
export ENVIRONMENT=production

# ELK Stack
export LOGSTASH_HOST=localhost
export LOGSTASH_PORT=5000

# External Services (optional)
export AUTH_SERVICE_HOST=localhost
export AUTH_SERVICE_PORT=50052
export USER_SERVICE_HOST=localhost  
export USER_SERVICE_PORT=50053
export PAYMENT_SERVICE_HOST=localhost
export PAYMENT_SERVICE_PORT=50054
```

### Multi-Service Setup
```bash
# Start multiple services for testing
chmod +x scripts/run-services.sh
./scripts/run-services.sh

# Test cross-service communication
go run cmd/test-cross-service/main.go
```

Chi tiết về cross-service communication xem trong [CROSS_SERVICE_GUIDE.md](CROSS_SERVICE_GUIDE.md).

## 📈 Kibana Setup

### 1. Create Index Pattern
1. Mở Kibana: http://localhost:5601
2. Vào **Stack Management** > **Index Patterns**
3. Tạo index pattern: `golang-logs-*`
4. Chọn time field: `@timestamp`
5. Click **Create index pattern**

### 2. View Logs
1. Vào **Discover**
2. Chọn index pattern: `golang-logs-*`
3. Xem logs real-time từ gRPC service

### 3. Create Dashboards
- **gRPC Requests**: Method calls, response times, error rates
- **Cross-Service Calls**: External service latency, success rates
- **Metadata Operations**: CRUD operations, cache hits/misses
- **Error Monitoring**: Error types, stack traces, service health

## 📝 Log Examples

### gRPC Request Log
```json
{
  "@timestamp": "2024-12-15T10:30:00Z",
  "level": "info",
  "message": "gRPC request processed",
  "service": "golang-elk-project",
  "environment": "production",
  "fields": {
    "method": "/metadata.MetadataService/SetMetadata",
    "duration": "15.2ms",
    "status": "OK",
    "client_ip": "172.20.0.1",
    "metadata_key": "user_preference"
  }
}
```

### Cross-Service Call Log
```json
{
  "@timestamp": "2024-12-15T10:30:00Z",
  "level": "info",
  "message": "External service call completed",
  "service": "golang-elk-project",
  "fields": {
    "target_service": "auth-service",
    "target_host": "localhost:50052",
    "method": "GetMetadata",
    "duration": "45.8ms",
    "status": "success"
  }
}
```

### Error Log
```json
{
  "@timestamp": "2024-12-15T10:30:00Z",
  "level": "error",
  "message": "Failed to connect to external service",
  "service": "golang-elk-project",
  "fields": {
    "error": "connection refused",
    "target_service": "user-service",
    "target_host": "localhost:50053",
    "retry_count": 3
  }
}
```

## 🧪 Testing

### Unit Tests
```bash
# Run all tests
go test ./...

# Test với coverage
go test -cover ./...

# Test specific package
go test ./pkg/storage/
```

### Integration Tests
```bash
# Test gRPC client
go run cmd/test-client/main.go

# Test cross-service functionality
go run cmd/test-cross-service/main.go
```

### Load Testing
```bash
# Using ghz for gRPC load testing
ghz --insecure --proto proto/metadata_service.proto \
  --call metadata.MetadataService/ListMetadata \
  --total 1000 --concurrency 10 \
  localhost:50051
```

## 🚀 Development

### Local Development
```bash
# Start ELK stack
cd elk/
docker-compose up -d

# Run gRPC server locally
cd ..
go run cmd/grpc-server/main.go

# In another terminal, run test client
go run cmd/test-client/main.go
```

### Regenerate Protobuf (nếu cần)
```bash
# Install protoc-gen-go
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Generate protobuf code
protoc --go_out=. --go_opt=paths=source_relative \
  --go-grpc_out=. --go-grpc_opt=paths=source_relative \
  proto/metadata_service.proto
```

### Build Docker Image
```bash
# Build image
docker build -t golang-elk-grpc .

# Run container
docker run -p 50051:50051 \
  -e LOGSTASH_HOST=host.docker.internal \
  golang-elk-grpc
```

## 🐛 Troubleshooting

### gRPC Connection Issues
```bash
# Test gRPC server connectivity
grpcurl -plaintext localhost:50051 list

# Check server reflection
grpcurl -plaintext localhost:50051 list metadata.MetadataService
```

### Cross-Service Issues
```bash
# Check external service connectivity
nc -zv localhost 50052

# View cross-service logs
docker-compose logs golang-app | grep "external service"
```

### ELK Stack Issues
```bash
# Check Elasticsearch health
curl http://localhost:9200/_health

# Check Logstash pipeline
curl http://localhost:9600/_node/stats/pipelines

# View ELK logs
docker-compose logs elasticsearch
docker-compose logs logstash
docker-compose logs kibana
```

### Memory Storage Issues
```bash
# Check metadata storage stats via gRPC
grpcurl -plaintext localhost:50051 metadata.MetadataService/ListMetadata
```

## 🛑 Stop Services

### Stop All Services
```bash
# Stop full stack
docker-compose down

# Stop with volume cleanup
docker-compose down -v
```

### Stop ELK Only
```bash
cd elk/
docker-compose down
```

## 📚 Tech Stack

- **Go 1.23**: Programming language
- **gRPC**: High-performance RPC framework
- **Protocol Buffers**: Serialization format
- **Logrus**: Structured logging library
- **Elasticsearch 8.11**: Search and analytics engine
- **Logstash 8.11**: Log processing pipeline
- **Kibana 8.11**: Data visualization dashboard
- **Docker**: Containerization platform

## 📖 Documentation

- [Cross-Service Guide](CROSS_SERVICE_GUIDE.md) - Chi tiết về cross-service communication
- [ELK Summary](summary.md) - Tổng quan về ELK Stack
- [Protobuf Schema](proto/metadata_service.proto) - API definitions

---

🎉 **Happy gRPC & ELK Logging!** 🚀 
