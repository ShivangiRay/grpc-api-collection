package main

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"time"

	proto "github.com/ShivangiRay/grpc-api-collection/grpc/proto"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

// Global gRPC client instance.
//
// INTERVIEW KNOWLEDGE: Why is the client connection persistent?
// 1. Thread Safety: The `grpc.ClientConn` and generated client stubs (e.g. `proto.NewProductServiceClient`)
//    are completely thread-safe. They are designed to be shared concurrently across multiple goroutines.
// 2. Multiplexing: Under the hood, gRPC multiplexes multiple active RPCs over a single underlying TCP connection.
// 3. Efficiency & Resource Preservation: Establishing a new gRPC connection (TCP handshake, TLS handshake, HTTP/2 setting exchange)
//    takes time and consumes system resources (sockets, ports). Doing this on every single REST API request is a major
//    anti-pattern and will exhaust port limits under high load.
//    We establish the connection ONCE at server boot and reuse it indefinitely.
var client proto.ProductServiceClient

// mapGrpcErrorToHttp maps a gRPC status error to the appropriate HTTP status code.
//
// INTERVIEW KNOWLEDGE: Error Code Mapping
// gRPC uses a set of 16 canonical error codes (e.g., `codes.NotFound`, `codes.InvalidArgument`).
// When building an HTTP gateway, we must translate these back into standard HTTP status codes:
// - `codes.InvalidArgument` -> 400 Bad Request
// - `codes.NotFound` -> 404 Not Found
// - `codes.AlreadyExists` -> 409 Conflict
// - `codes.Unauthenticated` -> 401 Unauthorized
// - `codes.PermissionDenied` -> 403 Forbidden
// - `codes.Internal` -> 500 Internal Server Error
func mapGrpcErrorToHttp(err error) (int, string) {
	st, ok := status.FromError(err)
	if !ok {
		return http.StatusInternalServerError, "Internal Server Error"
	}

	switch st.Code() {
	case codes.InvalidArgument:
		return http.StatusBadRequest, st.Message()
	case codes.NotFound:
		return http.StatusNotFound, st.Message()
	case codes.AlreadyExists:
		return http.StatusConflict, st.Message()
	case codes.Unauthenticated:
		return http.StatusUnauthorized, st.Message()
	case codes.PermissionDenied:
		return http.StatusForbidden, st.Message()
	default:
		return http.StatusInternalServerError, "Internal Server Error: " + st.Message()
	}
}

func main() {
	// 1. Dial the backend gRPC server
	// We use `grpc.WithTransportCredentials(insecure.NewCredentials())` because we are running
	// locally without SSL/TLS certificates configured.
	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("failed to connect to gRPC server at localhost:50051: %v", err)
	}
	defer conn.Close()

	// Initialize the gRPC service client stub
	client = proto.NewProductServiceClient(conn)

	r := gin.Default()

	// Register REST routes that act as wrappers to gRPC calls
	v1 := r.Group("/api/v1/grpc")
	{
		products := v1.Group("/products")
		{
			products.POST("", handleCreateProduct)
			products.GET("/:id", handleGetProduct)
			products.PATCH("/:id", handleUpdateProduct)
			products.DELETE("/:id", handleDeleteProduct)
		}
	}

	log.Println("Gin gRPC Gateway starting on :8082...")
	if err := r.Run(":8082"); err != nil {
		log.Fatalf("failed to run gin gateway: %v", err)
	}
}

func handleCreateProduct(c *gin.Context) {
	var body struct {
		Name        string  `json:"name" binding:"required"`
		Description string  `json:"description"`
		Price       float64 `json:"price" binding:"required,gt=0"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload: " + err.Error()})
		return
	}

	// Create a context with a timeout for the gRPC call.
	//
	// INTERVIEW KNOWLEDGE: Why Context timeouts?
	// Network calls can hang indefinitely due to network splits or slow backend services.
	// Setting a timeout (e.g. 5 seconds) ensures the client doesn't block indefinitely,
	// reclaiming resources and returning a quick error response to the user.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Make the remote gRPC call
	resp, err := client.CreateProduct(ctx, &proto.CreateProductRequest{
		Name:        body.Name,
		Description: body.Description,
		Price:       body.Price,
	})

	if err != nil {
		statusC, msg := mapGrpcErrorToHttp(err)
		c.JSON(statusC, gin.H{"error": msg})
		return
	}

	// Return response payload
	c.JSON(http.StatusCreated, gin.H{
		"id":          resp.Id,
		"name":        resp.Name,
		"description": resp.Description,
		"price":       resp.Price,
		"created_at":  resp.CreatedAt,
		"updated_at":  resp.UpdatedAt,
	})
}

func handleGetProduct(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := client.GetProduct(ctx, &proto.GetProductRequest{Id: id})
	if err != nil {
		statusC, msg := mapGrpcErrorToHttp(err)
		c.JSON(statusC, gin.H{"error": msg})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":          resp.Id,
		"name":        resp.Name,
		"description": resp.Description,
		"price":       resp.Price,
		"created_at":  resp.CreatedAt,
		"updated_at":  resp.UpdatedAt,
	})
}

func handleUpdateProduct(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	var body struct {
		Name        *string  `json:"name"`
		Description *string  `json:"description"`
		Price       *float64 `json:"price"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload: " + err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Prepare gRPC update request. Since gRPC request fields are optional pointers in Go
	// when compiled from proto3 optional keyword, we can assign them directly.
	req := &proto.UpdateProductRequest{Id: id}
	if body.Name != nil {
		req.Name = body.Name
	}
	if body.Description != nil {
		req.Description = body.Description
	}
	if body.Price != nil {
		req.Price = body.Price
	}

	resp, err := client.UpdateProduct(ctx, req)
	if err != nil {
		statusC, msg := mapGrpcErrorToHttp(err)
		c.JSON(statusC, gin.H{"error": msg})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":          resp.Id,
		"name":        resp.Name,
		"description": resp.Description,
		"price":       resp.Price,
		"created_at":  resp.CreatedAt,
		"updated_at":  resp.UpdatedAt,
	})
}

func handleDeleteProduct(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = client.DeleteProduct(ctx, &proto.DeleteProductRequest{Id: id})
	if err != nil {
		statusC, msg := mapGrpcErrorToHttp(err)
		c.JSON(statusC, gin.H{"error": msg})
		return
	}

	c.Status(http.StatusNoContent)
}
