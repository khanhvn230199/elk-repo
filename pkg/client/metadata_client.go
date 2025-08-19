package client

import (
	"context"
	"fmt"
	"time"

	pb "golang-elk-project/pb"

	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

// MetadataClient manages connections to other metadata services
type MetadataClient struct {
	connections map[string]*grpc.ClientConn
	clients     map[string]pb.MetadataServiceClient
	logger      *logrus.Logger
}

// ServiceConfig holds configuration for a service connection
type ServiceConfig struct {
	Name    string
	Host    string
	Port    string
	Timeout time.Duration
}

// NewMetadataClient creates a new metadata client manager
func NewMetadataClient(logger *logrus.Logger) *MetadataClient {
	return &MetadataClient{
		connections: make(map[string]*grpc.ClientConn),
		clients:     make(map[string]pb.MetadataServiceClient),
		logger:      logger,
	}
}

// AddService adds a new service connection
func (mc *MetadataClient) AddService(config ServiceConfig) error {
	address := fmt.Sprintf("%s:%s", config.Host, config.Port)

	// Set default timeout if not provided
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}

	// Create connection with timeout
	ctx, cancel := context.WithTimeout(context.Background(), config.Timeout)
	defer cancel()

	conn, err := grpc.DialContext(ctx, address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(), // Wait for connection to be ready
	)
	if err != nil {
		mc.logger.WithError(err).WithFields(logrus.Fields{
			"service": config.Name,
			"address": address,
		}).Error("Failed to connect to service")
		return fmt.Errorf("failed to connect to service %s at %s: %w", config.Name, address, err)
	}

	// Create client
	client := pb.NewMetadataServiceClient(conn)

	// Store connection and client
	mc.connections[config.Name] = conn
	mc.clients[config.Name] = client

	mc.logger.WithFields(logrus.Fields{
		"service": config.Name,
		"address": address,
	}).Info("Successfully connected to service")

	return nil
}

// GetMetadataFromService retrieves metadata from a specific service
func (mc *MetadataClient) GetMetadataFromService(ctx context.Context, serviceName, metadataID string, extraMetadata map[string]string) (*pb.GetMetadataResponse, error) {
	client, exists := mc.clients[serviceName]
	if !exists {
		return nil, fmt.Errorf("service %s is not configured", serviceName)
	}

	// Add metadata to context
	if len(extraMetadata) > 0 {
		md := metadata.New(extraMetadata)
		ctx = metadata.NewOutgoingContext(ctx, md)
	}

	// Add tracer metadata
	ctx = metadata.AppendToOutgoingContext(ctx,
		"x-calling-service", "metadata-service",
		"x-operation", "cross-service-get-metadata",
		"x-trace-id", fmt.Sprintf("trace-%d", time.Now().UnixNano()),
	)

	mc.logger.WithFields(logrus.Fields{
		"target_service": serviceName,
		"metadata_id":    metadataID,
		"operation":      "GetMetadata",
	}).Info("Calling external service for metadata")

	response, err := client.GetMetadata(ctx, &pb.GetMetadataRequest{
		Id: metadataID,
	})

	if err != nil {
		mc.logger.WithError(err).WithFields(logrus.Fields{
			"target_service": serviceName,
			"metadata_id":    metadataID,
		}).Error("Failed to get metadata from external service")
		return nil, err
	}

	mc.logger.WithFields(logrus.Fields{
		"target_service": serviceName,
		"metadata_id":    metadataID,
		"success":        response.Success,
	}).Info("Successfully retrieved metadata from external service")

	return response, nil
}

// ListMetadataFromService retrieves metadata list from a specific service
func (mc *MetadataClient) ListMetadataFromService(ctx context.Context, serviceName string, req *pb.ListMetadataRequest, extraMetadata map[string]string) (*pb.ListMetadataResponse, error) {
	client, exists := mc.clients[serviceName]
	if !exists {
		return nil, fmt.Errorf("service %s is not configured", serviceName)
	}

	// Add metadata to context
	if len(extraMetadata) > 0 {
		md := metadata.New(extraMetadata)
		ctx = metadata.NewOutgoingContext(ctx, md)
	}

	// Add tracer metadata
	ctx = metadata.AppendToOutgoingContext(ctx,
		"x-calling-service", "metadata-service",
		"x-operation", "cross-service-list-metadata",
		"x-trace-id", fmt.Sprintf("trace-%d", time.Now().UnixNano()),
	)

	mc.logger.WithFields(logrus.Fields{
		"target_service":  serviceName,
		"filter_service":  req.ServiceName,
		"filter_endpoint": req.Endpoint,
		"page":            req.Page,
		"page_size":       req.PageSize,
		"operation":       "ListMetadata",
	}).Info("Calling external service for metadata list")

	response, err := client.ListMetadata(ctx, req)

	if err != nil {
		mc.logger.WithError(err).WithFields(logrus.Fields{
			"target_service": serviceName,
			"filter_service": req.ServiceName,
		}).Error("Failed to list metadata from external service")
		return nil, err
	}

	mc.logger.WithFields(logrus.Fields{
		"target_service": serviceName,
		"total_count":    response.TotalCount,
		"success":        response.Success,
	}).Info("Successfully retrieved metadata list from external service")

	return response, nil
}

// GetAuthMetadataFromService retrieves auth metadata from a specific service
func (mc *MetadataClient) GetAuthMetadataFromService(ctx context.Context, serviceName string, req *pb.GetAuthMetadataRequest, extraMetadata map[string]string) (*pb.ListMetadataResponse, error) {
	client, exists := mc.clients[serviceName]
	if !exists {
		return nil, fmt.Errorf("service %s is not configured", serviceName)
	}

	// Add metadata to context
	if len(extraMetadata) > 0 {
		md := metadata.New(extraMetadata)
		ctx = metadata.NewOutgoingContext(ctx, md)
	}

	// Add tracer metadata
	ctx = metadata.AppendToOutgoingContext(ctx,
		"x-calling-service", "metadata-service",
		"x-operation", "cross-service-get-auth-metadata",
		"x-trace-id", fmt.Sprintf("trace-%d", time.Now().UnixNano()),
	)

	mc.logger.WithFields(logrus.Fields{
		"target_service": serviceName,
		"page":           req.Page,
		"page_size":      req.PageSize,
		"endpoint":       req.Endpoint,
		"operation":      "GetAuthMetadata",
	}).Info("Calling external service for auth metadata")

	response, err := client.GetAuthMetadata(ctx, req)

	if err != nil {
		mc.logger.WithError(err).WithFields(logrus.Fields{
			"target_service": serviceName,
		}).Error("Failed to get auth metadata from external service")
		return nil, err
	}

	mc.logger.WithFields(logrus.Fields{
		"target_service": serviceName,
		"total_count":    response.TotalCount,
		"success":        response.Success,
	}).Info("Successfully retrieved auth metadata from external service")

	return response, nil
}

// Close closes all connections
func (mc *MetadataClient) Close() {
	for serviceName, conn := range mc.connections {
		if err := conn.Close(); err != nil {
			mc.logger.WithError(err).WithField("service", serviceName).Error("Failed to close connection")
		} else {
			mc.logger.WithField("service", serviceName).Info("Connection closed successfully")
		}
	}

	// Clear maps
	mc.connections = make(map[string]*grpc.ClientConn)
	mc.clients = make(map[string]pb.MetadataServiceClient)
}

// GetAvailableServices returns list of configured services
func (mc *MetadataClient) GetAvailableServices() []string {
	services := make([]string, 0, len(mc.clients))
	for serviceName := range mc.clients {
		services = append(services, serviceName)
	}
	return services
}

// IsServiceAvailable checks if a service is configured and connected
func (mc *MetadataClient) IsServiceAvailable(serviceName string) bool {
	_, exists := mc.clients[serviceName]
	return exists
}
