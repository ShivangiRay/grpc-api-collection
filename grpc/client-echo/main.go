package main

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"time"

	proto "github.com/ShivangiRay/grpc-api-collection/grpc/proto"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

// Global gRPC client connection
var client proto.ProductServiceClient

// mapGrpcErrorToHttp maps a gRPC status error to an Echo HTTP error.
//
// INTERVIEW KNOWLEDGE: Centralized Error Mapping
// Returning `echo.NewHTTPError` allows Echo's error handler to seamlessly format the error.
func mapGrpcErrorToHttp(err error) error {
	st, ok := status.FromError(err)
	if !ok {
		return echo.NewHTTPError(http.StatusInternalServerError, "Internal Server Error")
	}

	switch st.Code() {
	case codes.InvalidArgument:
		return echo.NewHTTPError(http.StatusBadRequest, st.Message())
	case codes.NotFound:
		return echo.NewHTTPError(http.StatusNotFound, st.Message())
	case codes.AlreadyExists:
		return echo.NewHTTPError(http.StatusConflict, st.Message())
	case codes.Unauthenticated:
		return echo.NewHTTPError(http.StatusUnauthorized, st.Message())
	case codes.PermissionDenied:
		return echo.NewHTTPError(http.StatusForbidden, st.Message())
	default:
		return echo.NewHTTPError(http.StatusInternalServerError, "Internal Server Error: "+st.Message())
	}
}

func main() {
	// Connect to backend gRPC server on port 50051
	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("failed to connect to gRPC server: %v", err)
	}
	defer conn.Close()

	client = proto.NewProductServiceClient(conn)

	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Register REST routes forwarding to gRPC server
	v1 := e.Group("/api/v1/grpc")
	{
		products := v1.Group("/products")
		{
			products.POST("", handleCreateProduct)
			products.GET("/:id", handleGetProduct)
			products.PATCH("/:id", handleUpdateProduct)
			products.DELETE("/:id", handleDeleteProduct)
		}
	}

	log.Println("Echo gRPC Gateway starting on :8083...")
	if err := e.Start(":8083"); err != nil {
		log.Fatalf("failed to run echo gateway: %v", err)
	}
}

func handleCreateProduct(c echo.Context) error {
	var body struct {
		Name        string  `json:"name"`
		Description string  `json:"description"`
		Price       float64 `json:"price"`
	}

	if err := c.Bind(&body); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid payload: "+err.Error())
	}

	if body.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "name is required")
	}
	if body.Price <= 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "price must be greater than zero")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := client.CreateProduct(ctx, &proto.CreateProductRequest{
		Name:        body.Name,
		Description: body.Description,
		Price:       body.Price,
	})
	if err != nil {
		return mapGrpcErrorToHttp(err)
	}

	return c.JSON(http.StatusCreated, echo.Map{
		"id":          resp.Id,
		"name":        resp.Name,
		"description": resp.Description,
		"price":       resp.Price,
		"created_at":  resp.CreatedAt,
		"updated_at":  resp.UpdatedAt,
	})
}

func handleGetProduct(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid ID format")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := client.GetProduct(ctx, &proto.GetProductRequest{Id: id})
	if err != nil {
		return mapGrpcErrorToHttp(err)
	}

	return c.JSON(http.StatusOK, echo.Map{
		"id":          resp.Id,
		"name":        resp.Name,
		"description": resp.Description,
		"price":       resp.Price,
		"created_at":  resp.CreatedAt,
		"updated_at":  resp.UpdatedAt,
	})
}

func handleUpdateProduct(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid ID format")
	}

	var body struct {
		Name        *string  `json:"name"`
		Description *string  `json:"description"`
		Price       *float64 `json:"price"`
	}

	if err := c.Bind(&body); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid payload: "+err.Error())
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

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
		return mapGrpcErrorToHttp(err)
	}

	return c.JSON(http.StatusOK, echo.Map{
		"id":          resp.Id,
		"name":        resp.Name,
		"description": resp.Description,
		"price":       resp.Price,
		"created_at":  resp.CreatedAt,
		"updated_at":  resp.UpdatedAt,
	})
}

func handleDeleteProduct(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid ID format")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = client.DeleteProduct(ctx, &proto.DeleteProductRequest{Id: id})
	if err != nil {
		return mapGrpcErrorToHttp(err)
	}

	return c.NoContent(http.StatusNoContent)
}
