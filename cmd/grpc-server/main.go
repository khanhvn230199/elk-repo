package main

import (
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	grpcapi "golang-elk-project/api/grpc"
	pb "golang-elk-project/pb"
	"golang-elk-project/pkg/client"
	"golang-elk-project/pkg/logger"
	"golang-elk-project/pkg/storage"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	// Initialize logger
	elkLogger := logger.NewELKLogger()

	// Initialize storage
	storage := storage.NewMemoryStorage()

	// Create gRPC server
	server := grpc.NewServer()

	// Register metadata service
	metadataServer := grpcapi.NewMetadataServer(storage, elkLogger)

	// Configure external services (example configuration)
	// You can configure these via environment variables or config files
	if authServiceHost := getEnv("AUTH_SERVICE_HOST", ""); authServiceHost != "" {
		authServicePort := getEnv("AUTH_SERVICE_PORT", "50052")
		err := metadataServer.AddExternalService(client.ServiceConfig{
			Name:    "auth-service",
			Host:    authServiceHost,
			Port:    authServicePort,
			Timeout: 30 * time.Second,
		})
		if err != nil {
			elkLogger.WithError(err).Warn("Failed to connect to auth service")
		} else {
			elkLogger.Info("Successfully configured auth service connection")
		}
	}

	if userServiceHost := getEnv("USER_SERVICE_HOST", ""); userServiceHost != "" {
		userServicePort := getEnv("USER_SERVICE_PORT", "50053")
		err := metadataServer.AddExternalService(client.ServiceConfig{
			Name:    "user-service",
			Host:    userServiceHost,
			Port:    userServicePort,
			Timeout: 30 * time.Second,
		})
		if err != nil {
			elkLogger.WithError(err).Warn("Failed to connect to user service")
		} else {
			elkLogger.Info("Successfully configured user service connection")
		}
	}

	if paymentServiceHost := getEnv("PAYMENT_SERVICE_HOST", ""); paymentServiceHost != "" {
		paymentServicePort := getEnv("PAYMENT_SERVICE_PORT", "50054")
		err := metadataServer.AddExternalService(client.ServiceConfig{
			Name:    "payment-service",
			Host:    paymentServiceHost,
			Port:    paymentServicePort,
			Timeout: 30 * time.Second,
		})
		if err != nil {
			elkLogger.WithError(err).Warn("Failed to connect to payment service")
		} else {
			elkLogger.Info("Successfully configured payment service connection")
		}
	}

	// Register service
	pb.RegisterMetadataServiceServer(server, metadataServer)

	// Enable reflection for grpcurl testing
	reflection.Register(server)

	// Start server
	port := getEnv("GRPC_PORT", "50051")
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		elkLogger.WithError(err).Fatal("Failed to listen on port " + port)
	}

	elkLogger.WithField("port", port).Info("🚀 Starting gRPC server with cross-service capabilities")

	// Handle graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		elkLogger.Info("🛑 Shutting down gRPC server...")
		server.GracefulStop()
	}()

	// Start serving
	if err := server.Serve(listener); err != nil {
		elkLogger.WithError(err).Fatal("❌ Failed to serve gRPC server")
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
