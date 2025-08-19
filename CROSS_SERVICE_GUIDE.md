# Cross-Service Metadata Guide

Hướng dẫn sử dụng tính năng gọi metadata từ service khác.

## Tổng quan

Metadata service bây giờ hỗ trợ gọi sang các service khác để lấy metadata. Điều này hữu ích khi:

- Service A cần lấy metadata từ Service B
- Cần tổng hợp metadata từ nhiều service
- Muốn có central metadata aggregation

## Cấu hình External Services

### 1. Environment Variables

Cấu hình các service khác thông qua environment variables:

```bash
# Auth Service
export AUTH_SERVICE_HOST=localhost
export AUTH_SERVICE_PORT=50052

# User Service  
export USER_SERVICE_HOST=localhost
export USER_SERVICE_PORT=50053

# Payment Service
export PAYMENT_SERVICE_HOST=localhost
export PAYMENT_SERVICE_PORT=50054
```

### 2. Khởi chạy với cấu hình

```bash
# Start main metadata service (port 50051)
AUTH_SERVICE_HOST=localhost AUTH_SERVICE_PORT=50052 go run cmd/grpc-server/main.go

# Hoặc với Docker
docker run -e AUTH_SERVICE_HOST=auth-service -e AUTH_SERVICE_PORT=50052 metadata-service
```

## API Methods

### 1. GetAvailableServices

Lấy danh sách các service đã được cấu hình:

```bash
grpcurl -plaintext localhost:50051 metadata.MetadataService/GetAvailableServices
```

Response:
```json
{
  "services": ["auth-service", "user-service", "payment-service"],
  "success": true,
  "message": "Available services retrieved successfully"
}
```

### 2. GetExternalMetadata

Lấy metadata cụ thể từ service khác:

```bash
grpcurl -plaintext \
  -d '{"service_name": "auth-service", "metadata_id": "metadata-123"}' \
  localhost:50051 metadata.MetadataService/GetExternalMetadata
```

### 3. ListExternalMetadata

Lấy danh sách metadata từ service khác với filter:

```bash
grpcurl -plaintext \
  -d '{
    "target_service_name": "auth-service",
    "service_name": "auth",
    "endpoint": "/login",
    "page": 1,
    "page_size": 10
  }' \
  localhost:50051 metadata.MetadataService/ListExternalMetadata
```

## Ví dụ sử dụng

### Scenario: Auth service cần lấy metadata từ User service

1. **Cấu hình User service connection:**
```bash
export USER_SERVICE_HOST=user-service.internal
export USER_SERVICE_PORT=50053
```

2. **Gọi API để lấy metadata:**
```go
// Trong auth service
client := pb.NewMetadataServiceClient(conn)

// Lấy metadata từ user service
response, err := client.GetExternalMetadata(ctx, &pb.GetExternalMetadataRequest{
    ServiceName: "user-service",
    MetadataId:  "user-profile-123",
})

if err != nil {
    log.Printf("Failed to get metadata from user service: %v", err)
    return
}

if response.Success {
    userMetadata := response.Metadata
    log.Printf("User metadata: %+v", userMetadata)
}
```

### Scenario: Dashboard service tổng hợp metadata từ nhiều service

```go
// Lấy auth metadata
authResp, _ := client.ListExternalMetadata(ctx, &pb.ListExternalMetadataRequest{
    TargetServiceName: "auth-service",
    ServiceName:       "auth",
    Page:              1,
    PageSize:          50,
})

// Lấy payment metadata  
paymentResp, _ := client.ListExternalMetadata(ctx, &pb.ListExternalMetadataRequest{
    TargetServiceName: "payment-service", 
    ServiceName:       "payment",
    Page:              1,
    PageSize:          50,
})

// Tổng hợp data
allMetadata := append(authResp.MetadataList, paymentResp.MetadataList...)
```

## Logging & Tracing

Tất cả cross-service calls đều được log vào ELK với:

### Tracer Logs

```json
{
  "service_name": "tracer",
  "operation": "GET_EXTERNAL_METADATA",
  "target_service": "auth-service",
  "metadata_id": "metadata-123",
  "source_service": "auth",
  "endpoint": "/login",
  "grpc_metadata": "{\"x-calling-service\":\"metadata-service\"}",
  "x-trace-id": "trace-1234567890"
}
```

### Filter trong Kibana

- `service_name: "tracer"` - Tất cả tracer logs
- `operation: "GET_EXTERNAL_METADATA"` - Cross-service get operations
- `operation: "LIST_EXTERNAL_METADATA"` - Cross-service list operations
- `target_service: "auth-service"` - Calls đến auth service
- `status: "ERROR"` - Chỉ lỗi

## Testing

### 1. Test với sample client

```bash
go run cmd/test-cross-service/main.go
```

### 2. Test với grpcurl

```bash
# Lấy available services
grpcurl -plaintext localhost:50051 metadata.MetadataService/GetAvailableServices

# Test external metadata call
grpcurl -plaintext \
  -H "x-trace-id: test-trace-123" \
  -H "x-user-id: user456" \
  -d '{"service_name": "auth-service", "metadata_id": "test-id"}' \
  localhost:50051 metadata.MetadataService/GetExternalMetadata
```

## Error Handling

### Common Errors

1. **Service not configured:**
```json
{
  "success": false,
  "message": "service auth-service is not available"
}
```

2. **Connection failed:**
```json
{
  "success": false, 
  "message": "Failed to get metadata from auth-service: connection refused"
}
```

3. **Timeout:**
```json
{
  "success": false,
  "message": "Failed to get metadata from auth-service: context deadline exceeded"
}
```

### Error Logs

Tất cả lỗi đều được log vào ELK:
```json
{
  "service_name": "tracer",
  "operation": "GET_EXTERNAL_METADATA", 
  "status": "ERROR",
  "error": "connection refused",
  "target_service": "auth-service"
}
```

## Best Practices

### 1. Timeout Configuration

```go
err := metadataServer.AddExternalService(client.ServiceConfig{
    Name:    "auth-service",
    Host:    "auth-service.internal", 
    Port:    "50052",
    Timeout: 30 * time.Second, // Reasonable timeout
})
```

### 2. Circuit Breaker Pattern

Implement circuit breaker để tránh cascade failure:

```go
// Pseudo code
if circuitBreaker.IsOpen("auth-service") {
    return &pb.GetMetadataResponse{
        Success: false,
        Message: "auth-service is temporarily unavailable",
    }, nil
}
```

### 3. Caching

Cache metadata để giảm cross-service calls:

```go
// Check cache first
if cached := cache.Get(metadataID); cached != nil {
    return cached, nil
}

// Call external service if not cached
response, err := client.GetExternalMetadata(...)
if err == nil && response.Success {
    cache.Set(metadataID, response, 5*time.Minute)
}
```

### 4. Monitoring

Monitor cross-service calls:
- Response time
- Error rate  
- Success rate
- Service availability

## Troubleshooting

### 1. Service không connect được

```bash
# Check network connectivity
telnet auth-service.internal 50052

# Check service logs
kubectl logs auth-service-pod

# Check DNS resolution
nslookup auth-service.internal
```

### 2. Slow response

```bash
# Check ELK logs cho response time
# Filter: service_name:"tracer" AND operation:"GET_EXTERNAL_METADATA"
# Sort by response_time_ms desc
```

### 3. Memory leaks

```bash
# Monitor connection pool
# Ensure connections are properly closed
defer conn.Close()
```

## Architecture Diagram

```
┌─────────────────┐    gRPC     ┌─────────────────┐
│   Auth Service  │◄──────────► │ Metadata Service │
│   (port 50052)  │             │   (port 50051)   │
└─────────────────┘             └─────────────────┘
                                         ▲
┌─────────────────┐    gRPC              │
│   User Service  │◄─────────────────────┤
│   (port 50053)  │                      │
└─────────────────┘                      ▼
                                ┌─────────────────┐
┌─────────────────┐             │   ELK Stack     │
│ Payment Service │◄────────────│   (Logging)     │
│   (port 50054)  │             └─────────────────┘
└─────────────────┘
```

Với setup này, bạn có thể dễ dàng gọi metadata từ service này sang service khác với full logging và tracing! 🚀 