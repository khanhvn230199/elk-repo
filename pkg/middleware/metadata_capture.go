package middleware

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	pb "golang-elk-project/pb"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// MetadataCaptureConfig holds configuration for metadata capture middleware
type MetadataCaptureConfig struct {
	GRPCClient    pb.MetadataServiceClient
	ServiceName   string
	Logger        *logrus.Logger
	EnableCapture bool
	MaxBodySize   int64 // Max size to capture for request/response bodies
}

// responseWriter wraps gin.ResponseWriter to capture response data
type responseWriter struct {
	gin.ResponseWriter
	body       *bytes.Buffer
	statusCode int
}

func (rw *responseWriter) Write(data []byte) (int, error) {
	// Capture response body
	rw.body.Write(data)
	return rw.ResponseWriter.Write(data)
}

func (rw *responseWriter) WriteHeader(statusCode int) {
	rw.statusCode = statusCode
	rw.ResponseWriter.WriteHeader(statusCode)
}

// MetadataCaptureMiddleware creates middleware that captures request/response metadata
func MetadataCaptureMiddleware(config *MetadataCaptureConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !config.EnableCapture {
			c.Next()
			return
		}

		startTime := time.Now()

		// Capture request data
		var requestBody string
		if c.Request.Body != nil && c.Request.ContentLength > 0 && c.Request.ContentLength <= config.MaxBodySize {
			bodyBytes, err := io.ReadAll(c.Request.Body)
			if err == nil {
				requestBody = string(bodyBytes)
				// Restore the body for downstream handlers
				c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			}
		}

		// Capture headers
		headers := make(map[string]string)
		for key, values := range c.Request.Header {
			if len(values) > 0 {
				headers[key] = values[0] // Take first value
			}
		}

		// Capture query params
		queryParams := make(map[string]string)
		for key, values := range c.Request.URL.Query() {
			if len(values) > 0 {
				queryParams[key] = values[0] // Take first value
			}
		}

		// Wrap response writer to capture response
		responseBuffer := &bytes.Buffer{}
		wrappedWriter := &responseWriter{
			ResponseWriter: c.Writer,
			body:           responseBuffer,
			statusCode:     http.StatusOK,
		}
		c.Writer = wrappedWriter

		// Process request
		c.Next()

		// Calculate response time
		responseTime := time.Since(startTime)

		// Capture response body (limit size)
		responseBody := responseBuffer.String()
		if int64(len(responseBody)) > config.MaxBodySize {
			responseBody = responseBody[:config.MaxBodySize] + "...[truncated]"
		}

		// Prepare metadata for storage
		metadata := &pb.StoreMetadataRequest{
			ServiceName:    config.ServiceName,
			Endpoint:       c.Request.URL.Path,
			Method:         c.Request.Method,
			StatusCode:     int32(wrappedWriter.statusCode),
			Headers:        headers,
			QueryParams:    queryParams,
			RequestBody:    requestBody,
			ResponseBody:   responseBody,
			ResponseTimeMs: responseTime.Milliseconds(),
			ClientIp:       c.ClientIP(),
			UserAgent:      c.Request.UserAgent(),
			CustomFields:   extractCustomFields(c),
		}

		// Store metadata asynchronously via gRPC
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			response, err := config.GRPCClient.StoreMetadata(ctx, metadata)
			if err != nil {
				config.Logger.WithError(err).Error("Failed to store metadata via gRPC")
				return
			}

			if response.Success {
				config.Logger.WithFields(logrus.Fields{
					"metadata_id":   response.Id,
					"endpoint":      metadata.Endpoint,
					"method":        metadata.Method,
					"status_code":   metadata.StatusCode,
					"response_time": metadata.ResponseTimeMs,
				}).Info("Metadata stored successfully")
			} else {
				config.Logger.WithField("error", response.Message).Error("Failed to store metadata")
			}
		}()
	}
}

// extractCustomFields extracts custom fields from gin context
func extractCustomFields(c *gin.Context) map[string]string {
	customFields := make(map[string]string)

	// Add user ID if available
	if userID, exists := c.Get("user_id"); exists {
		if uid, ok := userID.(string); ok {
			customFields["user_id"] = uid
		}
	}

	// Add request ID if available
	if requestID, exists := c.Get("request_id"); exists {
		if rid, ok := requestID.(string); ok {
			customFields["request_id"] = rid
		}
	}

	// Add trace ID if available
	if traceID := c.GetHeader("X-Trace-ID"); traceID != "" {
		customFields["trace_id"] = traceID
	}

	// Add session ID if available
	if sessionID := c.GetHeader("X-Session-ID"); sessionID != "" {
		customFields["session_id"] = sessionID
	}

	return customFields
}

// MetadataQueryMiddleware provides endpoints to query stored metadata
func MetadataQueryMiddleware(grpcClient pb.MetadataServiceClient, logger *logrus.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Only handle metadata query endpoints
		if !strings.HasPrefix(c.Request.URL.Path, "/api/metadata") {
			c.Next()
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		switch c.Request.Method {
		case "GET":
			if strings.HasSuffix(c.Request.URL.Path, "/list") {
				handleListMetadata(ctx, c, grpcClient, logger)
			} else {
				// Get by ID - extract ID from path
				pathParts := strings.Split(strings.Trim(c.Request.URL.Path, "/"), "/")
				if len(pathParts) >= 3 {
					id := pathParts[len(pathParts)-1]
					handleGetMetadata(ctx, c, grpcClient, logger, id)
				} else {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid metadata ID"})
				}
			}
		case "PUT":
			pathParts := strings.Split(strings.Trim(c.Request.URL.Path, "/"), "/")
			if len(pathParts) >= 3 {
				id := pathParts[len(pathParts)-1]
				handleUpdateMetadata(ctx, c, grpcClient, logger, id)
			} else {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid metadata ID"})
			}
		case "DELETE":
			pathParts := strings.Split(strings.Trim(c.Request.URL.Path, "/"), "/")
			if len(pathParts) >= 3 {
				id := pathParts[len(pathParts)-1]
				handleDeleteMetadata(ctx, c, grpcClient, logger, id)
			} else {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid metadata ID"})
			}
		default:
			c.Next()
		}
	}
}

func handleListMetadata(ctx context.Context, c *gin.Context, grpcClient pb.MetadataServiceClient, logger *logrus.Logger) {
	req := &pb.ListMetadataRequest{}

	// Parse query parameters
	if pageStr := c.Query("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil {
			req.Page = int32(page)
		}
	}
	if pageSizeStr := c.Query("page_size"); pageSizeStr != "" {
		if pageSize, err := strconv.Atoi(pageSizeStr); err == nil {
			req.PageSize = int32(pageSize)
		}
	}
	req.ServiceName = c.Query("service_name")
	req.Endpoint = c.Query("endpoint")
	req.Method = c.Query("method")

	response, err := grpcClient.ListMetadata(ctx, req)
	if err != nil {
		logger.WithError(err).Error("Failed to list metadata")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list metadata"})
		return
	}

	c.JSON(http.StatusOK, response)
}

func handleGetMetadata(ctx context.Context, c *gin.Context, grpcClient pb.MetadataServiceClient, logger *logrus.Logger, id string) {
	req := &pb.GetMetadataRequest{Id: id}

	response, err := grpcClient.GetMetadata(ctx, req)
	if err != nil {
		logger.WithError(err).Error("Failed to get metadata")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get metadata"})
		return
	}

	if !response.Success {
		c.JSON(http.StatusNotFound, gin.H{"error": response.Message})
		return
	}

	c.JSON(http.StatusOK, response)
}

func handleUpdateMetadata(ctx context.Context, c *gin.Context, grpcClient pb.MetadataServiceClient, logger *logrus.Logger, id string) {
	var updateReq struct {
		CustomFields map[string]string `json:"custom_fields"`
		ResponseBody string            `json:"response_body"`
	}

	if err := c.ShouldBindJSON(&updateReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}

	req := &pb.UpdateMetadataRequest{
		Id:           id,
		CustomFields: updateReq.CustomFields,
		ResponseBody: updateReq.ResponseBody,
	}

	response, err := grpcClient.UpdateMetadata(ctx, req)
	if err != nil {
		logger.WithError(err).Error("Failed to update metadata")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update metadata"})
		return
	}

	c.JSON(http.StatusOK, response)
}

func handleDeleteMetadata(ctx context.Context, c *gin.Context, grpcClient pb.MetadataServiceClient, logger *logrus.Logger, id string) {
	req := &pb.DeleteMetadataRequest{Id: id}

	response, err := grpcClient.DeleteMetadata(ctx, req)
	if err != nil {
		logger.WithError(err).Error("Failed to delete metadata")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete metadata"})
		return
	}

	c.JSON(http.StatusOK, response)
}
