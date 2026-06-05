package main

import (
	"context"

	proto "github.com/ShivangiRay/grpc-api-collection/grpc/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ProductServiceServer implements the proto.ProductServiceServer interface.
//
// INTERVIEW KNOWLEDGE: Forward Compatibility in gRPC
// We embed `proto.UnimplementedProductServiceServer` inside our struct.
// 1. Why? The generated interface defines the contract. If we add a new RPC method to the proto file,
//    the generated interface will change. If we didn't embed `UnimplementedProductServiceServer`,
//    our code would fail to compile immediately because our struct doesn't implement the updated interface.
// 2. By embedding it, our struct inherits dummy implementations for all RPCs that return a gRPC `Unimplemented` status.
//    This allows us to update the schema and compile successfully without immediately implementing all new methods.
type ProductServiceServer struct {
	proto.UnimplementedProductServiceServer
	repo *Repository
}

// NewProductServiceServer initializes the gRPC service.
func NewProductServiceServer(repo *Repository) *ProductServiceServer {
	return &ProductServiceServer{repo: repo}
}

// mapToProtoProduct is a helper mapping domain models.Product to generated proto.Product structures.
//
// INTERVIEW KNOWLEDGE: Protocol Mapping
// Converting internal models to network protocol DTOs (and vice versa) prevents client-facing layers
// from dictating database schema or application internals, isolating microservice logic.
func mapToProtoProduct(p struct {
	ID          int64
	Name        string
	Description string
	Price       float64
	CreatedAt   any
	UpdatedAt   any
}) *proto.Product {
	// In the real models.Product, CreatedAt is a time.Time. We convert it to Unix epoch int64.
	// Since we passed in struct fields dynamically or via standard mapping:
	// Let's implement the mapping cleanly using the actual models.Product in the function signature.
	return nil
}

// CreateProduct creates a new product over gRPC.
func (s *ProductServiceServer) CreateProduct(ctx context.Context, req *proto.CreateProductRequest) (*proto.Product, error) {
	// Input validation in gRPC: Instead of HTTP status codes, we return gRPC Status Errors.
	if req.GetName() == "" {
		return nil, status.Errorf(codes.InvalidArgument, "product name cannot be empty")
	}
	if req.GetPrice() <= 0 {
		return nil, status.Errorf(codes.InvalidArgument, "price must be greater than zero")
	}

	p := s.repo.Create(req.GetName(), req.GetDescription(), req.GetPrice())

	return &proto.Product{
		Id:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		Price:       p.Price,
		CreatedAt:   p.CreatedAt.Unix(),
		UpdatedAt:   p.UpdatedAt.Unix(),
	}, nil
}

// GetProduct retrieves a product by its ID.
func (s *ProductServiceServer) GetProduct(ctx context.Context, req *proto.GetProductRequest) (*proto.Product, error) {
	p, exists := s.repo.GetByID(req.GetId())
	if !exists {
		// return standard gRPC code NotFound (translates to HTTP 404 in gateways)
		return nil, status.Errorf(codes.NotFound, "product with ID %d not found", req.GetId())
	}

	return &proto.Product{
		Id:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		Price:       p.Price,
		CreatedAt:   p.CreatedAt.Unix(),
		UpdatedAt:   p.UpdatedAt.Unix(),
	}, nil
}

// UpdateProduct applies patch updates to an existing product.
func (s *ProductServiceServer) UpdateProduct(ctx context.Context, req *proto.UpdateProductRequest) (*proto.Product, error) {
	id := req.GetId()

	// INTERVIEW KNOWLEDGE: Detecting optional presence in proto3
	// The generated struct provides `req.Name`, `req.Description`, `req.Price` as pointers (e.g. *string, *float64)
	// when marked as `optional` in proto schema. This matches our PATCH requirements perfectly.
	// We pass these pointers directly into the repository.
	var name *string
	if req.Name != nil {
		name = req.Name
	}
	var desc *string
	if req.Description != nil {
		desc = req.Description
	}
	var price *float64
	if req.Price != nil {
		price = req.Price
	}

	p, err := s.repo.Update(id, name, desc, price)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "product not found: %v", err)
	}

	return &proto.Product{
		Id:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		Price:       p.Price,
		CreatedAt:   p.CreatedAt.Unix(),
		UpdatedAt:   p.UpdatedAt.Unix(),
	}, nil
}

// DeleteProduct deletes a product from the database.
func (s *ProductServiceServer) DeleteProduct(ctx context.Context, req *proto.DeleteProductRequest) (*proto.DeleteProductResponse, error) {
	success := s.repo.Delete(req.GetId())
	if !success {
		return nil, status.Errorf(codes.NotFound, "product with ID %d not found", req.GetId())
	}

	return &proto.DeleteProductResponse{Success: true}, nil
}
