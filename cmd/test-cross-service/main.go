package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	pb "golang-elk-project/pb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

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
		"client-type":    "cross-service-test",
		"api-version":    "v1.0",
		"trace-id":       "cross-service-trace-789",
		"request-source": "cross-service-test",
	})
	ctx = metadata.NewOutgoingContext(ctx, md)

	fmt.Println("🚀 Testing Cross-Service Metadata Operations")
	fmt.Println(strings.Repeat("=", 50))

	// Test 1: Get Available Services
	fmt.Println("\n1️⃣  Testing GetAvailableServices...")
	availableResp, err := client.GetAvailableServices(ctx, &pb.GetAvailableServicesRequest{})
	if err != nil {
		log.Printf("❌ GetAvailableServices failed: %v", err)
	} else {
		fmt.Printf("✅ Available services: %v\n", availableResp.Services)
		fmt.Printf("Success: %v, Message: %s\n", availableResp.Success, availableResp.Message)
	}

	// Test 2: Store some test metadata first
	fmt.Println("\n2️⃣  Storing test metadata...")
	storeReq := &pb.StoreMetadataRequest{
		ServiceName: "auth",
		Endpoint:    "/api/auth/login",
		Method:      "POST",
		StatusCode:  200,
		Headers: map[string]string{
			"Content-Type":  "application/json",
			"Authorization": "Bearer token123",
		},
		QueryParams: map[string]string{
			"redirect": "/dashboard",
		},
		RequestBody:    `{"username": "testuser", "password": "password123"}`,
		ResponseBody:   `{"success": true, "token": "jwt-token-here", "user_id": "user123"}`,
		ResponseTimeMs: 250,
		ClientIp:       "192.168.1.100",
		UserAgent:      "CrossServiceTestClient/1.0",
		CustomFields: map[string]string{
			"environment":   "testing",
			"region":        "us-east-1",
			"login_attempt": "1",
			"auth_method":   "password",
		},
	}

	storeResp, err := client.StoreMetadata(ctx, storeReq)
	if err != nil {
		log.Fatalf("StoreMetadata failed: %v", err)
	}
	fmt.Printf("✅ Metadata stored: ID=%s, Success=%v\n", storeResp.Id, storeResp.Success)

	// Test 3: Try to get metadata from external service (will fail if no external service configured)
	if len(availableResp.Services) > 0 {
		fmt.Println("\n3️⃣  Testing GetExternalMetadata...")
		externalService := availableResp.Services[0]

		externalReq := &pb.GetExternalMetadataRequest{
			ServiceName: externalService,
			MetadataId:  storeResp.Id,
		}

		externalResp, err := client.GetExternalMetadata(ctx, externalReq)
		if err != nil {
			log.Printf("❌ GetExternalMetadata failed: %v", err)
		} else {
			fmt.Printf("✅ External metadata retrieved from %s:\n", externalService)
			fmt.Printf("Success: %v, Message: %s\n", externalResp.Success, externalResp.Message)
			if externalResp.Metadata != nil {
				fmt.Printf("Metadata ID: %s, Service: %s, Endpoint: %s\n",
					externalResp.Metadata.Id,
					externalResp.Metadata.ServiceName,
					externalResp.Metadata.Endpoint)
			}
		}

		// Test 4: List external metadata
		fmt.Println("\n4️⃣  Testing ListExternalMetadata...")
		listExternalReq := &pb.ListExternalMetadataRequest{
			TargetServiceName: externalService,
			ServiceName:       "auth", // Filter for auth service metadata
			Page:              1,
			PageSize:          10,
		}

		listExternalResp, err := client.ListExternalMetadata(ctx, listExternalReq)
		if err != nil {
			log.Printf("❌ ListExternalMetadata failed: %v", err)
		} else {
			fmt.Printf("✅ External metadata list retrieved from %s:\n", externalService)
			fmt.Printf("Total count: %d, Success: %v\n", listExternalResp.TotalCount, listExternalResp.Success)

			for i, metadata := range listExternalResp.MetadataList {
				fmt.Printf("  %d. ID: %s, Service: %s, Endpoint: %s, Status: %d\n",
					i+1, metadata.Id, metadata.ServiceName, metadata.Endpoint, metadata.StatusCode)
			}
		}
	} else {
		fmt.Println("\n3️⃣  ⚠️  No external services configured - skipping cross-service tests")
		fmt.Println("     To test cross-service calls, configure external services with:")
		fmt.Println("     export AUTH_SERVICE_HOST=localhost")
		fmt.Println("     export AUTH_SERVICE_PORT=50052")
	}

	// Test 5: Regular GetMetadata for comparison
	fmt.Println("\n5️⃣  Testing regular GetMetadata for comparison...")
	getReq := &pb.GetMetadataRequest{
		Id: storeResp.Id,
	}

	getResp, err := client.GetMetadata(ctx, getReq)
	if err != nil {
		log.Printf("❌ GetMetadata failed: %v", err)
	} else {
		fmt.Printf("✅ Local metadata retrieved:\n")
		fmt.Printf("Success: %v, Message: %s\n", getResp.Success, getResp.Message)
		if getResp.Metadata != nil {
			metadata := getResp.Metadata
			fmt.Printf("ID: %s\n", metadata.Id)
			fmt.Printf("Service: %s\n", metadata.ServiceName)
			fmt.Printf("Endpoint: %s\n", metadata.Endpoint)
			fmt.Printf("Method: %s\n", metadata.Method)
			fmt.Printf("Status: %d\n", metadata.StatusCode)
			fmt.Printf("Response Time: %dms\n", metadata.ResponseTimeMs)

			// Print custom fields (including gRPC metadata)
			if len(metadata.CustomFields) > 0 {
				fmt.Printf("Custom Fields:\n")
				for k, v := range metadata.CustomFields {
					fmt.Printf("  %s: %s\n", k, v)
				}
			}
		}
	}

	fmt.Println("\n🎉 Cross-service metadata testing completed!")
	fmt.Println("Check ELK logs for detailed tracing information.")
}
