# Golang ELK Project

Một ứng dụng Go REST API với tích hợp ELK Stack (Elasticsearch, Logstash, Kibana) để logging và monitoring.

## 🚀 Tính năng

- **REST API** với Gin framework
- **Structured Logging** với Logrus
- **ELK Stack Integration** để centralized logging
- **Docker & Docker Compose** setup
- **Real-time log monitoring** với Kibana
- **Health checks** và error handling
- **Middleware logging** cho HTTP requests

## 📁 Cấu trúc project

```
golang-elk-project/
├── main.go                          # Main application
├── pkg/
│   ├── logger/
│   │   └── elk_logger.go           # ELK logger implementation
│   └── middleware/
│       └── logging.go              # HTTP logging middleware
├── elk-config/
│   └── logstash/
│       ├── config/
│       │   └── logstash.yml       # Logstash configuration
│       └── pipeline/
│           └── logstash.conf      # Log processing pipeline
├── docker-compose.yml              # Docker services
├── Dockerfile                      # Go app container
├── go.mod                         # Go dependencies
└── README.md                      # Documentation
```

## 🛠️ Setup & Installation

### Prerequisites
- Docker & Docker Compose
- Go 1.21+ (for local development)

### 1. Clone & Setup
```bash
# Clone project
git clone <repository-url>
cd golang-elk-project

# Download Go dependencies (for local development)
go mod tidy
```

### 2. Start ELK Stack + Go App
```bash
# Start all services
docker-compose up -d

# Check services status
docker-compose ps

# View logs
docker-compose logs -f golang-app
docker-compose logs -f logstash
```

### 3. Access URLs
- **Go API**: http://localhost:8080
- **Elasticsearch**: http://localhost:9200
- **Kibana**: http://localhost:5601

## 📊 API Endpoints

### Health Check
```bash
curl http://localhost:8080/health
```

### Users API
```bash
# Get all users
curl http://localhost:8080/users

# Get user by ID
curl http://localhost:8080/users/1

# Create new user
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name": "John Doe", "email": "john@example.com"}'
```

### Testing & Logs
```bash
# Generate test logs
curl -X POST http://localhost:8080/generate-logs

# Simulate error
curl http://localhost:8080/error
```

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
3. Xem logs real-time từ Go application

### 3. Create Dashboards
- **HTTP Requests**: Status codes, response times, endpoints
- **Error Monitoring**: Error rates, error messages
- **Service Metrics**: Request volume, user activities

## 🔧 Configuration

### Environment Variables
```bash
# Go Application
SERVICE_NAME=golang-elk-project
ENVIRONMENT=production
LOGSTASH_HOST=localhost
LOGSTASH_PORT=5002

# ELK Stack
ELASTICSEARCH_URL=http://localhost:9200
KIBANA_URL=http://localhost:5601
```

### Log Levels
- `DEBUG`: Detailed information for debugging
- `INFO`: General information about application flow
- `WARN`: Warning messages for potential issues
- `ERROR`: Error messages for failures

## 🚀 Development

### Local Development
```bash
# Run Go app locally (ELK stack in Docker)
docker-compose up -d elasticsearch kibana logstash
go run main.go
```

### Build Docker Image
```bash
# Build image
docker build -t golang-elk-app .

# Run container
docker run -p 8080:8080 golang-elk-app
```

## 📝 Log Examples

### Application Log
```json
{
  "@timestamp": "2024-08-15T10:30:00Z",
  "level": "info",
  "message": "User created successfully",
  "service": "golang-elk-project",
  "environment": "production",
  "fields": {
    "user_id": 4,
    "user_name": "John Doe",
    "user_email": "john@example.com"
  }
}
```

### HTTP Request Log
```json
{
  "@timestamp": "2024-08-15T10:30:00Z",
  "level": "info",
  "message": "HTTP Request",
  "service": "golang-elk-project",
  "fields": {
    "method": "POST",
    "path": "/users",
    "status_code": 201,
    "latency": "15.2ms",
    "client_ip": "172.20.0.1",
    "user_agent": "curl/7.64.1"
  }
}
```

## 🐛 Troubleshooting

### Logstash Connection Issues
```bash
# Check Logstash logs
docker-compose logs logstash

# Test Logstash port
nc -zv localhost 5002
```

### Elasticsearch Issues
```bash
# Check Elasticsearch health
curl http://localhost:9200/_health

# View indices
curl http://localhost:9200/_cat/indices
```

### Go App Issues
```bash
# Check app logs
docker-compose logs golang-app

# Check app health
curl http://localhost:8080/health
```

## 🛑 Stop Services
```bash
# Stop all services
docker-compose down

# Stop and remove volumes
docker-compose down -v
```

## 📚 Tech Stack

- **Go**: Programming language
- **Gin**: Web framework
- **Logrus**: Structured logging
- **Elasticsearch**: Search and analytics engine
- **Logstash**: Log processing pipeline
- **Kibana**: Data visualization
- **Docker**: Containerization

---

🎉 **Happy Logging!** 🚀 


protoc --go_out=pb --go_opt=paths=source_relative --go-grpc_out=pb --go-grpc_opt=paths=source_relative metadata_service.proto



-- show index 
curl -X GET "localhost:9200/_cat/indices?v"


-- delete index 
curl -X DELETE "localhost:9200/golang-logs-2025.08.15"