#!/bin/bash

echo "🚀 Starting Golang ELK Project with gRPC Metadata Service"

# Function to cleanup background processes
cleanup() {
    echo "🛑 Shutting down services..."
    kill $GRPC_PID $HTTP_PID 2>/dev/null
    exit 0
}

# Set up signal handlers
trap cleanup SIGINT SIGTERM

# Start gRPC server in background
echo "📡 Starting gRPC Metadata Server on :50051..."
go run cmd/grpc-server/main.go &
GRPC_PID=$!

# Wait a moment for gRPC server to start
sleep 2

# Start HTTP server in background
echo "🌐 Starting HTTP Server on :8080..."
go run main.go &
HTTP_PID=$!

echo "✅ Services started:"
echo "   - gRPC Server: localhost:50051"
echo "   - HTTP Server: localhost:8080"
echo "   - Metadata API: localhost:8080/api/metadata/list"
echo ""
echo "💡 Test endpoints:"
echo "   curl http://localhost:8080/health"
echo "   curl http://localhost:8080/users"
echo "   curl -X POST http://localhost:8080/test-metadata -d '{\"test\":\"data\"}' -H 'Content-Type: application/json'"
echo "   curl http://localhost:8080/api/metadata/list"
echo ""
echo "Press Ctrl+C to stop all services"

# Wait for background processes
wait 


protoc --go_out=proto --go_opt=paths=source_relative --go-grpc_out=proto --go-grpc_opt=paths=source_relative proto/metadata_service.proto