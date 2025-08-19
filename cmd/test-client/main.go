package main

import (
	"context"
	"fmt"
	"log"

	pb "golang-elk-project/pb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

// testGetAuthMetadata demonstrates how to get auth service metadata
func testGetAuthMetadata(client pb.MetadataServiceClient) {
	fmt.Println("\n=== Testing GetAuthMetadata ===")

	// Get auth metadata with pagination
	req := &pb.GetAuthMetadataRequest{
		Page:     1,
		PageSize: 10,
		// Optional filters
		// Endpoint: "/login",
		// Method:   "POST",
	}

	// Add some gRPC metadata to demonstrate metadata extraction
	ctx := context.Background()
	ctx = metadata.AppendToOutgoingContext(ctx,
		"x-trace-id", "auth-trace-123",
		"x-user-id", "user-456",
		"x-client-type", "mobile-app",
	)

	response, err := client.GetAuthMetadata(ctx, req)
	if err != nil {
		log.Fatalf("GetAuthMetadata failed: %v", err)
	}

	if response.Success {
		fmt.Printf("✅ Auth metadata retrieved successfully!\n")
		fmt.Printf("Total count: %d\n", response.TotalCount)
		fmt.Printf("Page: %d, PageSize: %d\n", response.Page, response.PageSize)

		for i, metadata := range response.MetadataList {
			fmt.Printf("\n--- Auth Metadata %d ---\n", i+1)
			fmt.Printf("ID: %s\n", metadata.Id)
			fmt.Printf("Service: %s\n", metadata.ServiceName)
			fmt.Printf("Endpoint: %s\n", metadata.Endpoint)
			fmt.Printf("Method: %s\n", metadata.Method)
			fmt.Printf("Status: %d\n", metadata.StatusCode)
			fmt.Printf("Response Time: %dms\n", metadata.ResponseTimeMs)
			fmt.Printf("Client IP: %s\n", metadata.ClientIp)

			// Print custom fields (including gRPC metadata)
			if len(metadata.CustomFields) > 0 {
				fmt.Printf("Custom Fields:\n")
				for k, v := range metadata.CustomFields {
					fmt.Printf("  %s: %s\n", k, v)
				}
			}
		}
	} else {
		fmt.Printf("❌ Failed: %s\n", response.Message)
	}
}

// testListMetadataByService demonstrates how to filter metadata by service name
func testListMetadataByService(client pb.MetadataServiceClient, serviceName string) {
	fmt.Printf("\n=== Testing ListMetadata for service: %s ===\n", serviceName)

	req := &pb.ListMetadataRequest{
		ServiceName: serviceName, // Filter by specific service
		Page:        1,
		PageSize:    10,
	}

	ctx := context.Background()
	ctx = metadata.AppendToOutgoingContext(ctx,
		"x-operation", "filter-by-service",
		"x-target-service", serviceName,
	)

	response, err := client.ListMetadata(ctx, req)
	if err != nil {
		log.Fatalf("ListMetadata failed: %v", err)
	}

	if response.Success {
		fmt.Printf("✅ Found %d entries for service '%s'\n", response.TotalCount, serviceName)

		for i, metadata := range response.MetadataList {
			fmt.Printf("\n--- %s Metadata %d ---\n", serviceName, i+1)
			fmt.Printf("ID: %s\n", metadata.Id)
			fmt.Printf("Endpoint: %s\n", metadata.Endpoint)
			fmt.Printf("Method: %s\n", metadata.Method)
			fmt.Printf("Status: %d\n", metadata.StatusCode)
			fmt.Printf("Response Time: %dms\n", metadata.ResponseTimeMs)

			if len(metadata.CustomFields) > 0 {
				fmt.Printf("Custom Fields:\n")
				for k, v := range metadata.CustomFields {
					fmt.Printf("  %s: %s\n", k, v)
				}
			}
		}
	} else {
		fmt.Printf("❌ Failed: %s\n", response.Message)
	}
}

func main() {
	// Connect to gRPC server
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewMetadataServiceClient(conn)

	// Create context with gRPC metadata
	ctx := context.Background()
	md := metadata.New(map[string]string{
		"user-id":        "user123",
		"session-id":     "session456",
		"client-type":    "test-client",
		"api-version":    "v1.0",
		"trace-id":       "trace789",
		"request-source": "grpc-test",
	})
	ctx = metadata.NewOutgoingContext(ctx, md)

	// Test StoreMetadata with gRPC metadata
	log.Println("🧪 Testing StoreMetadata with gRPC metadata...")
	storeReq := &pb.StoreMetadataRequest{
		ServiceName: "test-service",
		Endpoint:    "/api/test",
		Method:      "POST",
		StatusCode:  200,
		Headers: map[string]string{
			"Content-Type":  "application/json",
			"Authorization": "Bearer token123",
		},
		QueryParams: map[string]string{
			"page": "1",
			"size": "10",
		},
		RequestBody:    `{"test": "data", "timestamp": "2024-01-01T00:00:00Z"}`,
		ResponseBody:   `{"success": true, "message": "Test successful"}`,
		ResponseTimeMs: 150,
		ClientIp:       "192.168.1.100",
		UserAgent:      "TestClient/1.0",
		CustomFields: map[string]string{
			"environment": "testing",
			"region":      "us-east-1",
		},
	}

	storeResp, err := client.StoreMetadata(ctx, storeReq)
	if err != nil {
		log.Fatalf("StoreMetadata failed: %v", err)
	}

	log.Printf("✅ StoreMetadata response: ID=%s, Success=%v, Message=%s",
		storeResp.Id, storeResp.Success, storeResp.Message)

	// Test GetMetadata with gRPC metadata
	log.Println("\n🔍 Testing GetMetadata with gRPC metadata...")
	getReq := &pb.GetMetadataRequest{
		Id: storeResp.Id,
	}

	getResp, err := client.GetMetadata(ctx, getReq)
	if err != nil {
		log.Fatalf("GetMetadata failed: %v", err)
	}

	if getResp.Success {
		metadata := getResp.Metadata
		log.Printf("✅ Retrieved metadata:")
		log.Printf("   ID: %s", metadata.Id)
		log.Printf("   Service: %s", metadata.ServiceName)
		log.Printf("   Endpoint: %s", metadata.Endpoint)
		log.Printf("   Method: %s", metadata.Method)
		log.Printf("   Status: %d", metadata.StatusCode)
		log.Printf("   Response Time: %dms", metadata.ResponseTimeMs)
		log.Printf("   Custom Fields: %v", metadata.CustomFields)
	}

	// Test ListMetadata with gRPC metadata
	log.Println("\n📋 Testing ListMetadata with gRPC metadata...")
	listReq := &pb.ListMetadataRequest{
		Page:        1,
		PageSize:    10,
		ServiceName: "test-service",
	}

	listResp, err := client.ListMetadata(ctx, listReq)
	if err != nil {
		log.Fatalf("ListMetadata failed: %v", err)
	}

	log.Printf("✅ ListMetadata response: Success=%v, Total=%d, Count=%d",
		listResp.Success, listResp.TotalCount, len(listResp.MetadataList))

	for i, md := range listResp.MetadataList {
		log.Printf("   [%d] %s %s %s (Status: %d)",
			i+1, md.Method, md.Endpoint, md.ServiceName, md.StatusCode)
	}

	// Test UpdateMetadata with gRPC metadata
	log.Println("\n🔄 Testing UpdateMetadata with gRPC metadata...")
	updateReq := &pb.UpdateMetadataRequest{
		Id:           storeResp.Id,
		ResponseBody: `{"success": true, "message": "Updated via gRPC with metadata"}`,
		CustomFields: map[string]string{
			"updated_by":    "grpc-client",
			"update_reason": "testing-metadata",
		},
	}

	updateResp, err := client.UpdateMetadata(ctx, updateReq)
	if err != nil {
		log.Fatalf("UpdateMetadata failed: %v", err)
	}

	log.Printf("✅ UpdateMetadata response: Success=%v, Message=%s",
		updateResp.Success, updateResp.Message)

	// Test with different metadata
	log.Println("\n🔄 Testing with different gRPC metadata...")
	newMD := metadata.New(map[string]string{
		"user-id":     "admin999",
		"session-id":  "admin-session",
		"client-type": "admin-client",
		"api-version": "v2.0",
		"admin-role":  "super-admin",
		"operation":   "bulk-test",
	})
	newCtx := metadata.NewOutgoingContext(context.Background(), newMD)

	// Store another metadata entry with different gRPC metadata
	storeReq2 := &pb.StoreMetadataRequest{
		ServiceName: "admin-service",
		Endpoint:    "/admin/users",
		Method:      "GET",
		StatusCode:  200,
		Headers: map[string]string{
			"Authorization": "Bearer admin-token",
		},
		RequestBody:    "",
		ResponseBody:   `{"users": [], "total": 0}`,
		ResponseTimeMs: 75,
		ClientIp:       "10.0.0.1",
		UserAgent:      "AdminClient/2.0",
		CustomFields: map[string]string{
			"environment": "production",
			"region":      "eu-west-1",
		},
	}

	storeResp2, err := client.StoreMetadata(newCtx, storeReq2)
	if err != nil {
		log.Fatalf("StoreMetadata (2nd) failed: %v", err)
	}

	log.Printf("✅ Second StoreMetadata response: ID=%s, Success=%v",
		storeResp2.Id, storeResp2.Success)

	// Store some auth service metadata for testing
	log.Println("\n🔐 Storing auth service metadata...")
	authStoreReq := &pb.StoreMetadataRequest{
		ServiceName: "auth",
		Endpoint:    "/auth/login",
		Method:      "POST",
		StatusCode:  200,
		Headers: map[string]string{
			"Content-Type":  "application/json",
			"Authorization": "Bearer auth-token",
		},
		RequestBody:    `{"username": "testuser", "password": "****"}`,
		ResponseBody:   `{"token": "jwt-token-here", "expires_in": 3600}`,
		ResponseTimeMs: 120,
		ClientIp:       "192.168.1.100",
		UserAgent:      "AuthClient/1.0",
		CustomFields: map[string]string{
			"auth_method": "password",
			"mfa_enabled": "false",
		},
	}

	authStoreResp, err := client.StoreMetadata(newCtx, authStoreReq)
	if err != nil {
		log.Fatalf("Auth StoreMetadata failed: %v", err)
	}

	log.Printf("✅ Auth metadata stored: ID=%s, Success=%v",
		authStoreResp.Id, authStoreResp.Success)

	// Test the new GetAuthMetadata function
	testGetAuthMetadata(client)

	// Test filtering by service name
	testListMetadataByService(client, "test-service")
	testListMetadataByService(client, "admin-service")
	testListMetadataByService(client, "auth")

	// Final list to see all entries
	log.Println("\n📋 Final ListMetadata to see all entries...")
	finalListReq := &pb.ListMetadataRequest{
		Page:     1,
		PageSize: 20,
	}

	finalListResp, err := client.ListMetadata(newCtx, finalListReq)
	if err != nil {
		log.Fatalf("Final ListMetadata failed: %v", err)
	}

	log.Printf("✅ Final list: Total=%d entries", finalListResp.TotalCount)
	for i, md := range finalListResp.MetadataList {
		log.Printf("   [%d] %s %s %s", i+1, md.Method, md.Endpoint, md.ServiceName)
		if len(md.CustomFields) > 0 {
			log.Printf("       Custom fields: %v", md.CustomFields)
		}
	}

	log.Println("\n🎉 gRPC metadata test completed successfully!")
}
