package grpc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	pb "golang-elk-project/pb"
	"golang-elk-project/pkg/client"
	"golang-elk-project/pkg/models"

	"github.com/sirupsen/logrus"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// MetadataServer implements the MetadataService gRPC service
type MetadataServer struct {
	pb.UnimplementedMetadataServiceServer
	storage        models.MetadataStorage
	logger         *logrus.Logger
	metadataClient *client.MetadataClient
}

// NewMetadataServer creates a new MetadataServer instance
func NewMetadataServer(storage models.MetadataStorage, logger *logrus.Logger) *MetadataServer {
	return &MetadataServer{
		storage:        storage,
		logger:         logger,
		metadataClient: client.NewMetadataClient(logger),
	}
}

// AddExternalService adds connection to another metadata service
func (s *MetadataServer) AddExternalService(config client.ServiceConfig) error {
	return s.metadataClient.AddService(config)
}

// GetExternalMetadata retrieves metadata from another service
func (s *MetadataServer) GetExternalMetadata(ctx context.Context, req *pb.GetExternalMetadataRequest) (*pb.GetMetadataResponse, error) {
	// Extract gRPC metadata for forwarding
	grpcMD := s.extractGRPCMetadata(ctx)

	// Log gRPC call
	s.logGRPCCall(ctx, "GetExternalMetadata", logrus.Fields{
		"target_service": req.ServiceName,
		"metadata_id":    req.MetadataId,
	})

	// Check if target service is available
	if !s.metadataClient.IsServiceAvailable(req.ServiceName) {
		err := fmt.Errorf("service %s is not available", req.ServiceName)
		s.logErrorToTracer(ctx, "GET_EXTERNAL_METADATA", err, logrus.Fields{
			"target_service": req.ServiceName,
			"metadata_id":    req.MetadataId,
		})
		return &pb.GetMetadataResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	// Call external service
	response, err := s.metadataClient.GetMetadataFromService(ctx, req.ServiceName, req.MetadataId, grpcMD)
	if err != nil {
		s.logErrorToTracer(ctx, "GET_EXTERNAL_METADATA", err, logrus.Fields{
			"target_service": req.ServiceName,
			"metadata_id":    req.MetadataId,
		})
		return &pb.GetMetadataResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to get metadata from %s: %v", req.ServiceName, err),
		}, nil
	}

	// Log successful cross-service call to tracer
	if response.Success && response.Metadata != nil {
		s.logCrossServiceToTracer(ctx, "GET_EXTERNAL_METADATA", req.ServiceName, response.Metadata)
	}

	s.logger.WithFields(logrus.Fields{
		"target_service": req.ServiceName,
		"metadata_id":    req.MetadataId,
		"success":        response.Success,
	}).Info("External metadata retrieved successfully")

	return response, nil
}

// ListExternalMetadata retrieves metadata list from another service
func (s *MetadataServer) ListExternalMetadata(ctx context.Context, req *pb.ListExternalMetadataRequest) (*pb.ListMetadataResponse, error) {
	// Extract gRPC metadata for forwarding
	grpcMD := s.extractGRPCMetadata(ctx)

	// Log gRPC call
	s.logGRPCCall(ctx, "ListExternalMetadata", logrus.Fields{
		"target_service":  req.TargetServiceName,
		"filter_service":  req.ServiceName,
		"filter_endpoint": req.Endpoint,
		"page":            req.Page,
		"page_size":       req.PageSize,
	})

	// Check if target service is available
	if !s.metadataClient.IsServiceAvailable(req.TargetServiceName) {
		err := fmt.Errorf("service %s is not available", req.TargetServiceName)
		s.logErrorToTracer(ctx, "LIST_EXTERNAL_METADATA", err, logrus.Fields{
			"target_service": req.TargetServiceName,
		})
		return &pb.ListMetadataResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	// Prepare list request
	listReq := &pb.ListMetadataRequest{
		ServiceName: req.ServiceName,
		Endpoint:    req.Endpoint,
		Method:      req.Method,
		Page:        req.Page,
		PageSize:    req.PageSize,
		FromDate:    req.FromDate,
		ToDate:      req.ToDate,
	}

	// Call external service
	response, err := s.metadataClient.ListMetadataFromService(ctx, req.TargetServiceName, listReq, grpcMD)
	if err != nil {
		s.logErrorToTracer(ctx, "LIST_EXTERNAL_METADATA", err, logrus.Fields{
			"target_service": req.TargetServiceName,
		})
		return &pb.ListMetadataResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to list metadata from %s: %v", req.TargetServiceName, err),
		}, nil
	}

	// Log successful cross-service call to tracer
	s.logCrossServiceListToTracer(ctx, "LIST_EXTERNAL_METADATA", req.TargetServiceName, response)

	s.logger.WithFields(logrus.Fields{
		"target_service": req.TargetServiceName,
		"total_count":    response.TotalCount,
		"success":        response.Success,
	}).Info("External metadata list retrieved successfully")

	return response, nil
}

// GetAvailableServices returns list of configured external services
func (s *MetadataServer) GetAvailableServices(ctx context.Context, req *pb.GetAvailableServicesRequest) (*pb.GetAvailableServicesResponse, error) {
	// Log gRPC call
	s.logGRPCCall(ctx, "GetAvailableServices", logrus.Fields{})

	services := s.metadataClient.GetAvailableServices()

	s.logger.WithField("service_count", len(services)).Info("Available services retrieved")

	return &pb.GetAvailableServicesResponse{
		Services: services,
		Success:  true,
		Message:  "Available services retrieved successfully",
	}, nil
}

// extractGRPCMetadata extracts metadata from gRPC context
func (s *MetadataServer) extractGRPCMetadata(ctx context.Context) map[string]string {
	grpcMD := make(map[string]string)

	if md, ok := metadata.FromIncomingContext(ctx); ok {
		for key, values := range md {
			if len(values) > 0 {
				// Store first value for each key
				grpcMD[key] = values[0]
			}
		}

		s.logger.WithField("grpc_metadata_keys", len(grpcMD)).Debug("Extracted gRPC metadata")
	}

	return grpcMD
}

// logGRPCCall logs gRPC call details with metadata
func (s *MetadataServer) logGRPCCall(ctx context.Context, method string, extraFields logrus.Fields) {
	fields := logrus.Fields{
		"grpc_method": method,
	}

	// Add gRPC metadata to log fields
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		for key, values := range md {
			if len(values) > 0 {
				fields[fmt.Sprintf("grpc_md_%s", key)] = values[0]
			}
		}
	}

	// Merge with extra fields
	for k, v := range extraFields {
		fields[k] = v
	}

	s.logger.WithFields(fields).Info("gRPC call received")
}

// logToTracer logs metadata and response to ELK with serviceName "tracer"
func (s *MetadataServer) logToTracer(ctx context.Context, metadata *models.Metadata, operation string) {
	// Extract gRPC metadata
	grpcMD := s.extractGRPCMetadata(ctx)

	// Create tracer log entry
	tracerFields := logrus.Fields{
		"service_name":     "tracer",
		"operation":        operation,
		"metadata_id":      metadata.ID,
		"target_service":   metadata.ServiceName,
		"endpoint":         metadata.Endpoint,
		"method":           metadata.Method,
		"status_code":      metadata.StatusCode,
		"response_time_ms": metadata.ResponseTimeMs,
		"client_ip":        metadata.ClientIP,
		"user_agent":       metadata.UserAgent,
		"created_at":       metadata.CreatedAt,
		"updated_at":       metadata.UpdatedAt,
	}

	// Add headers as JSON string
	if len(metadata.Headers) > 0 {
		if headersJSON, err := json.Marshal(metadata.Headers); err == nil {
			tracerFields["headers"] = string(headersJSON)
		}
	}

	// Add query params as JSON string
	if len(metadata.QueryParams) > 0 {
		if paramsJSON, err := json.Marshal(metadata.QueryParams); err == nil {
			tracerFields["query_params"] = string(paramsJSON)
		}
	}

	// Add request/response bodies (truncate if too long)
	if metadata.RequestBody != "" {
		requestBody := metadata.RequestBody
		if len(requestBody) > 1000 {
			requestBody = requestBody[:1000] + "...[truncated]"
		}
		tracerFields["request_body"] = requestBody
	}

	if metadata.ResponseBody != "" {
		responseBody := metadata.ResponseBody
		if len(responseBody) > 1000 {
			responseBody = responseBody[:1000] + "...[truncated]"
		}
		tracerFields["response_body"] = responseBody
	}

	// Add custom fields as JSON string
	if len(metadata.CustomFields) > 0 {
		if customJSON, err := json.Marshal(metadata.CustomFields); err == nil {
			tracerFields["custom_fields"] = string(customJSON)
		}
	}

	// Add gRPC metadata to tracer log
	if len(grpcMD) > 0 {
		if grpcJSON, err := json.Marshal(grpcMD); err == nil {
			tracerFields["grpc_metadata"] = string(grpcJSON)
		}

		// Also add individual gRPC metadata fields for easier filtering
		for key, value := range grpcMD {
			tracerFields[fmt.Sprintf("grpc_%s", key)] = value
		}
	}

	// Log to ELK with tracer service name
	s.logger.WithFields(tracerFields).Info("Tracer: Metadata operation logged")
}

// logErrorToTracer logs error operations to ELK with serviceName "tracer"
func (s *MetadataServer) logErrorToTracer(ctx context.Context, operation string, err error, extraFields logrus.Fields) {
	// Extract gRPC metadata
	grpcMD := s.extractGRPCMetadata(ctx)

	// Create tracer error log entry
	tracerFields := logrus.Fields{
		"service_name": "tracer",
		"operation":    operation,
		"status":       "ERROR",
		"error":        err.Error(),
	}

	// Add extra fields
	for k, v := range extraFields {
		tracerFields[k] = v
	}

	// Add gRPC metadata to tracer log
	if len(grpcMD) > 0 {
		if grpcJSON, err := json.Marshal(grpcMD); err == nil {
			tracerFields["grpc_metadata"] = string(grpcJSON)
		}

		// Also add individual gRPC metadata fields for easier filtering
		for key, value := range grpcMD {
			tracerFields[fmt.Sprintf("grpc_%s", key)] = value
		}
	}

	// Log error to ELK with tracer service name
	s.logger.WithFields(tracerFields).Error("Tracer: Error operation logged")
}

// logCrossServiceToTracer logs cross-service metadata operations
func (s *MetadataServer) logCrossServiceToTracer(ctx context.Context, operation, targetService string, metadata *pb.Metadata) {
	// Extract gRPC metadata
	grpcMD := s.extractGRPCMetadata(ctx)

	// Create tracer log entry for cross-service operation
	tracerFields := logrus.Fields{
		"service_name":     "tracer",
		"operation":        operation,
		"target_service":   targetService,
		"metadata_id":      metadata.Id,
		"source_service":   metadata.ServiceName,
		"endpoint":         metadata.Endpoint,
		"method":           metadata.Method,
		"status_code":      metadata.StatusCode,
		"response_time_ms": metadata.ResponseTimeMs,
		"client_ip":        metadata.ClientIp,
		"user_agent":       metadata.UserAgent,
		"created_at":       metadata.CreatedAt,
		"updated_at":       metadata.UpdatedAt,
	}

	// Add headers as JSON string
	if len(metadata.Headers) > 0 {
		if headersJSON, err := json.Marshal(metadata.Headers); err == nil {
			tracerFields["headers"] = string(headersJSON)
		}
	}

	// Add query params as JSON string
	if len(metadata.QueryParams) > 0 {
		if paramsJSON, err := json.Marshal(metadata.QueryParams); err == nil {
			tracerFields["query_params"] = string(paramsJSON)
		}
	}

	// Add custom fields as JSON string
	if len(metadata.CustomFields) > 0 {
		if customJSON, err := json.Marshal(metadata.CustomFields); err == nil {
			tracerFields["custom_fields"] = string(customJSON)
		}
	}

	// Add gRPC metadata to tracer log
	if len(grpcMD) > 0 {
		if grpcJSON, err := json.Marshal(grpcMD); err == nil {
			tracerFields["grpc_metadata"] = string(grpcJSON)
		}

		// Also add individual gRPC metadata fields for easier filtering
		for key, value := range grpcMD {
			tracerFields[fmt.Sprintf("grpc_%s", key)] = value
		}
	}

	// Log to ELK with tracer service name
	s.logger.WithFields(tracerFields).Info("Tracer: Cross-service metadata operation logged")
}

// logCrossServiceListToTracer logs cross-service list operations
func (s *MetadataServer) logCrossServiceListToTracer(ctx context.Context, operation, targetService string, response *pb.ListMetadataResponse) {
	// Extract gRPC metadata
	grpcMD := s.extractGRPCMetadata(ctx)

	// Create tracer log entry for cross-service list operation
	tracerFields := logrus.Fields{
		"service_name":   "tracer",
		"operation":      operation,
		"target_service": targetService,
		"total_count":    response.TotalCount,
		"page":           response.Page,
		"page_size":      response.PageSize,
		"success":        response.Success,
	}

	// Add gRPC metadata to tracer log
	if len(grpcMD) > 0 {
		if grpcJSON, err := json.Marshal(grpcMD); err == nil {
			tracerFields["grpc_metadata"] = string(grpcJSON)
		}

		// Also add individual gRPC metadata fields for easier filtering
		for key, value := range grpcMD {
			tracerFields[fmt.Sprintf("grpc_%s", key)] = value
		}
	}

	// Log to ELK with tracer service name
	s.logger.WithFields(tracerFields).Info("Tracer: Cross-service list operation logged")
}

// StoreMetadata stores metadata and response data
func (s *MetadataServer) StoreMetadata(ctx context.Context, req *pb.StoreMetadataRequest) (*pb.StoreMetadataResponse, error) {
	// Extract gRPC metadata
	grpcMD := s.extractGRPCMetadata(ctx)

	// Log gRPC call with metadata
	s.logGRPCCall(ctx, "StoreMetadata", logrus.Fields{
		"service_name": req.ServiceName,
		"endpoint":     req.Endpoint,
		"method":       req.Method,
		"status_code":  req.StatusCode,
	})

	// Merge gRPC metadata with custom fields
	customFields := make(map[string]string)
	if req.CustomFields != nil {
		for k, v := range req.CustomFields {
			customFields[k] = v
		}
	}

	// Add gRPC metadata to custom fields with prefix
	for k, v := range grpcMD {
		customFields[fmt.Sprintf("grpc_%s", k)] = v
	}

	metadata := &models.Metadata{
		ServiceName:    req.ServiceName,
		Endpoint:       req.Endpoint,
		Method:         req.Method,
		StatusCode:     req.StatusCode,
		Headers:        req.Headers,
		QueryParams:    req.QueryParams,
		RequestBody:    req.RequestBody,
		ResponseBody:   req.ResponseBody,
		ResponseTimeMs: req.ResponseTimeMs,
		ClientIP:       req.ClientIp,
		UserAgent:      req.UserAgent,
		CustomFields:   customFields, // Include gRPC metadata
	}

	if metadata.RequestBody == "error message" {
		s.logErrorToTracer(ctx, "STORE", errors.New("error message"), logrus.Fields{
			"service_name": "tracer",
			"endpoint":     req.Endpoint,
			"method":       req.Method,
			"status_code":  req.StatusCode,
		})
		return &pb.StoreMetadataResponse{
			Success: false,
			Message: "Failed to store metadata: " + errors.New("error message").Error(),
		}, nil
	}

	err := s.storage.Store(metadata)
	if err != nil {
		s.logger.WithError(err).Error("Failed to store metadata")
		s.logErrorToTracer(ctx, "STORE", err, logrus.Fields{
			"service_name": req.ServiceName,
			"endpoint":     req.Endpoint,
			"method":       req.Method,
			"status_code":  req.StatusCode,
		})
		return &pb.StoreMetadataResponse{
			Success: false,
			Message: "Failed to store metadata: " + err.Error(),
		}, err
	}

	s.logger.WithFields(logrus.Fields{
		"metadata_id":        metadata.ID,
		"grpc_metadata_keys": len(grpcMD),
	}).Info("Metadata stored successfully with gRPC metadata")

	return &pb.StoreMetadataResponse{
		Id:      metadata.ID,
		Success: true,
		Message: "Metadata stored successfully",
	}, nil
}

// GetMetadata retrieves metadata by ID
func (s *MetadataServer) GetMetadata(ctx context.Context, req *pb.GetMetadataRequest) (*pb.GetMetadataResponse, error) {
	// Log gRPC call with metadata
	s.logGRPCCall(ctx, "GetMetadata", logrus.Fields{
		"metadata_id": req.Id,
	})

	metadata, err := s.storage.GetByID(req.Id)
	if err != nil {
		s.logger.WithError(err).Error("Failed to get metadata")
		s.logErrorToTracer(ctx, "GET", err, logrus.Fields{
			"metadata_id": req.Id,
		})
		return &pb.GetMetadataResponse{
			Success: false,
			Message: "Failed to get metadata: " + err.Error(),
		}, nil // Don't return error for not found, return response with success=false
	}

	// Log to tracer service
	s.logToTracer(ctx, metadata, "GET")

	pbMetadata := s.modelToProto(metadata)

	return &pb.GetMetadataResponse{
		Metadata: pbMetadata,
		Success:  true,
		Message:  "Metadata retrieved successfully",
	}, nil
}

// ListMetadata lists metadata with filtering and pagination
func (s *MetadataServer) ListMetadata(ctx context.Context, req *pb.ListMetadataRequest) (*pb.ListMetadataResponse, error) {
	// Log gRPC call with metadata
	s.logGRPCCall(ctx, "ListMetadata", logrus.Fields{
		"page":         req.Page,
		"page_size":    req.PageSize,
		"service_name": req.ServiceName,
		"endpoint":     req.Endpoint,
		"method":       req.Method,
	})

	filter := &models.MetadataFilter{
		ServiceName: req.ServiceName,
		Endpoint:    req.Endpoint,
		Method:      req.Method,
		Page:        req.Page,
		PageSize:    req.PageSize,
	}

	// Convert protobuf timestamps to Go time
	if req.FromDate != nil {
		fromDate := req.FromDate.AsTime()
		filter.FromDate = &fromDate
	}
	if req.ToDate != nil {
		toDate := req.ToDate.AsTime()
		filter.ToDate = &toDate
	}

	metadataList, totalCount, err := s.storage.List(filter)
	if err != nil {
		s.logger.WithError(err).Error("Failed to list metadata")
		s.logErrorToTracer(ctx, "LIST", err, logrus.Fields{
			"page":         req.Page,
			"page_size":    req.PageSize,
			"service_name": req.ServiceName,
			"endpoint":     req.Endpoint,
			"method":       req.Method,
		})
		return &pb.ListMetadataResponse{
			Success: false,
			Message: "Failed to list metadata: " + err.Error(),
		}, err
	}

	// Log to tracer service for list operation
	grpcMD := s.extractGRPCMetadata(ctx)
	tracerFields := logrus.Fields{
		"service_name":    "tracer",
		"operation":       "LIST",
		"total_count":     totalCount,
		"page":            req.Page,
		"page_size":       req.PageSize,
		"filter_service":  req.ServiceName,
		"filter_endpoint": req.Endpoint,
		"filter_method":   req.Method,
	}

	// Add gRPC metadata
	if len(grpcMD) > 0 {
		if grpcJSON, err := json.Marshal(grpcMD); err == nil {
			tracerFields["grpc_metadata"] = string(grpcJSON)
		}
	}

	s.logger.WithFields(tracerFields).Info("Tracer: List operation logged")

	// Convert to protobuf
	pbMetadataList := make([]*pb.Metadata, len(metadataList))
	for i, metadata := range metadataList {
		pbMetadataList[i] = s.modelToProto(metadata)
	}

	return &pb.ListMetadataResponse{
		MetadataList: pbMetadataList,
		TotalCount:   totalCount,
		Page:         req.Page,
		PageSize:     req.PageSize,
		Success:      true,
		Message:      "Metadata listed successfully",
	}, nil
}

// UpdateMetadata updates existing metadata
func (s *MetadataServer) UpdateMetadata(ctx context.Context, req *pb.UpdateMetadataRequest) (*pb.UpdateMetadataResponse, error) {
	// Extract gRPC metadata
	grpcMD := s.extractGRPCMetadata(ctx)

	// Log gRPC call with metadata
	s.logGRPCCall(ctx, "UpdateMetadata", logrus.Fields{
		"metadata_id": req.Id,
	})

	updates := make(map[string]interface{})
	if req.ResponseBody != "" {
		updates["response_body"] = req.ResponseBody
	}

	// Merge custom fields with gRPC metadata
	if req.CustomFields != nil || len(grpcMD) > 0 {
		customFields := make(map[string]string)

		// Add existing custom fields
		if req.CustomFields != nil {
			for k, v := range req.CustomFields {
				customFields[k] = v
			}
		}

		// Add gRPC metadata with prefix
		for k, v := range grpcMD {
			customFields[fmt.Sprintf("grpc_%s", k)] = v
		}

		updates["custom_fields"] = customFields
	}

	err := s.storage.Update(req.Id, updates)
	if err != nil {
		s.logger.WithError(err).Error("Failed to update metadata")
		s.logErrorToTracer(ctx, "UPDATE", err, logrus.Fields{
			"metadata_id": req.Id,
		})
		return &pb.UpdateMetadataResponse{
			Success: false,
			Message: "Failed to update metadata: " + err.Error(),
		}, nil
	}

	// Get updated metadata for tracer logging
	if updatedMetadata, getErr := s.storage.GetByID(req.Id); getErr == nil {
		s.logToTracer(ctx, updatedMetadata, "UPDATE")
	}

	return &pb.UpdateMetadataResponse{
		Success: true,
		Message: "Metadata updated successfully",
	}, nil
}

// DeleteMetadata deletes metadata by ID
func (s *MetadataServer) DeleteMetadata(ctx context.Context, req *pb.DeleteMetadataRequest) (*pb.DeleteMetadataResponse, error) {
	// Get metadata before deletion for tracer logging
	var metadataForTracer *models.Metadata
	if metadata, getErr := s.storage.GetByID(req.Id); getErr == nil {
		metadataForTracer = metadata
	}

	// Log gRPC call with metadata
	s.logGRPCCall(ctx, "DeleteMetadata", logrus.Fields{
		"metadata_id": req.Id,
	})

	err := s.storage.Delete(req.Id)
	if err != nil {
		s.logger.WithError(err).Error("Failed to delete metadata")
		s.logErrorToTracer(ctx, "DELETE", err, logrus.Fields{
			"metadata_id": req.Id,
		})
		return &pb.DeleteMetadataResponse{
			Success: false,
			Message: "Failed to delete metadata: " + err.Error(),
		}, nil
	}

	// Log to tracer service if we had the metadata
	if metadataForTracer != nil {
		s.logToTracer(ctx, metadataForTracer, "DELETE")
	}

	return &pb.DeleteMetadataResponse{
		Success: true,
		Message: "Metadata deleted successfully",
	}, nil
}

// GetAuthMetadata retrieves metadata specifically for auth service
func (s *MetadataServer) GetAuthMetadata(ctx context.Context, req *pb.GetAuthMetadataRequest) (*pb.ListMetadataResponse, error) {
	// Log gRPC call with metadata
	s.logGRPCCall(ctx, "GetAuthMetadata", logrus.Fields{
		"page":      req.Page,
		"page_size": req.PageSize,
		"endpoint":  req.Endpoint,
		"method":    req.Method,
	})

	filter := &models.MetadataFilter{
		ServiceName: "auth", // Always filter for auth service
		Endpoint:    req.Endpoint,
		Method:      req.Method,
		Page:        req.Page,
		PageSize:    req.PageSize,
	}

	// Convert protobuf timestamps to Go time
	if req.FromDate != nil {
		fromDate := req.FromDate.AsTime()
		filter.FromDate = &fromDate
	}
	if req.ToDate != nil {
		toDate := req.ToDate.AsTime()
		filter.ToDate = &toDate
	}

	metadataList, totalCount, err := s.storage.List(filter)
	if err != nil {
		s.logger.WithError(err).Error("Failed to list auth metadata")
		s.logErrorToTracer(ctx, "GET_AUTH_METADATA", err, logrus.Fields{
			"page":      req.Page,
			"page_size": req.PageSize,
			"endpoint":  req.Endpoint,
			"method":    req.Method,
		})
		return &pb.ListMetadataResponse{
			Success: false,
			Message: "Failed to list auth metadata: " + err.Error(),
		}, err
	}

	// Log to tracer service for auth list operation
	grpcMD := s.extractGRPCMetadata(ctx)
	tracerFields := logrus.Fields{
		"service_name":    "tracer",
		"operation":       "GET_AUTH_METADATA",
		"total_count":     totalCount,
		"page":            req.Page,
		"page_size":       req.PageSize,
		"filter_service":  "auth",
		"filter_endpoint": req.Endpoint,
		"filter_method":   req.Method,
	}

	// Add gRPC metadata
	if len(grpcMD) > 0 {
		if grpcJSON, err := json.Marshal(grpcMD); err == nil {
			tracerFields["grpc_metadata"] = string(grpcJSON)
		}
	}

	s.logger.WithFields(tracerFields).Info("Tracer: Auth metadata retrieved")

	// Convert to protobuf
	pbMetadataList := make([]*pb.Metadata, len(metadataList))
	for i, metadata := range metadataList {
		pbMetadataList[i] = s.modelToProto(metadata)
	}

	return &pb.ListMetadataResponse{
		MetadataList: pbMetadataList,
		TotalCount:   totalCount,
		Page:         req.Page,
		PageSize:     req.PageSize,
		Success:      true,
		Message:      "Auth metadata retrieved successfully",
	}, nil
}

// modelToProto converts models.Metadata to pb.Metadata
func (s *MetadataServer) modelToProto(metadata *models.Metadata) *pb.Metadata {
	return &pb.Metadata{
		Id:             metadata.ID,
		ServiceName:    metadata.ServiceName,
		Endpoint:       metadata.Endpoint,
		Method:         metadata.Method,
		StatusCode:     metadata.StatusCode,
		CreatedAt:      timestamppb.New(metadata.CreatedAt),
		UpdatedAt:      timestamppb.New(metadata.UpdatedAt),
		Headers:        metadata.Headers,
		QueryParams:    metadata.QueryParams,
		RequestBody:    metadata.RequestBody,
		ResponseBody:   metadata.ResponseBody,
		ResponseTimeMs: metadata.ResponseTimeMs,
		ClientIp:       metadata.ClientIP,
		UserAgent:      metadata.UserAgent,
		CustomFields:   metadata.CustomFields,
	}
}
