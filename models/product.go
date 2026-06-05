package models

import "time"

// Product represents the core domain model for our CRUD application.
//
// INTERVIEW KNOWLEDGE: Why is the struct defined this way?
// 1. Separation of Concerns: We define models to represent the database or core domain entity.
//    However, clients should not always send all fields (like ID or CreatedAt) when creating/updating.
//    Therefore, we separate the database model (Product) from Request DTOs (CreateProductInput/UpdateProductInput).
// 2. Struct Tags: Go use backticks `` for struct metadata (tags).
//    - `json:"id"`: Configures the standard library `encoding/json` package to map this field to lowercase "id" in JSON.
//    - `xml:"id"`: Maps to XML.
//    - `binding:"required"` (Gin) / `validate:"required"` (Echo): Used by validators (like go-playground/validator) to run validation checks.
//
// INTERVIEW KNOWLEDGE: Why we choose int64 over int?
// 1. Platform Independence: An `int` in Go has a platform-dependent size. It is 32 bits (4 bytes) on 32-bit systems
//    and 64 bits (8 bytes) on 64-bit systems. For network protocols (like REST JSON or gRPC Protobuf) and database
//    clients, mismatching integer sizes can lead to buffer overflows, truncation, or serialization errors when
//    communicating between different CPU architectures.
// 2. Large Scale Safety: Database auto-incrementing primary keys can easily exceed the limits of a 32-bit integer (2.1 billion).
//    Using `int64` guarantees we can hold up to 9.2 quintillion IDs, making the application future-proof.
// 3. Protobuf Compatibility: Protocol buffers (gRPC) do not support a native platform-dependent `int`.
//    They require explicit sizes like `int64` or `int32`. Using `int64` in Go aligns cleanly with `int64` in protobuf.
type Product struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name" binding:"required"`
	Description string    `json:"description"`
	Price       float64   `json:"price" binding:"required,gt=0"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateProductInput defines the fields required when creating a new product.
// Notice we don't request ID or CreatedAt/UpdatedAt, as those are handled by the system.
type CreateProductInput struct {
	Name        string  `json:"name" binding:"required" example:"Wireless Mouse"`
	Description string  `json:"description" example:"Ergonomic 2.4GHz wireless mouse"`
	Price       float64 `json:"price" binding:"required,gt=0" example:"29.99"`
}

// UpdateProductInput defines fields that can be updated on a product.
// We use pointers for optional fields so we can distinguish between:
// - A field omitted from JSON (value is nil)
// - A field explicitly sent as empty (value points to empty string/zero)
//
// INTERVIEW KNOWLEDGE: Why use pointer types in DTOs?
// In Go, primitive types resolve to their zero value (e.g., "" for string, 0 for float64) when JSON binding occurs
// and the field is missing. Using pointers (e.g. *string) allows us to detect if the field was absent in the payload (nil)
// vs explicitly sent, enabling true partial updates (PATCH) rather than overwriting fields with zero values.
type UpdateProductInput struct {
	Name        *string  `json:"name" binding:"omitempty,required" example:"Wireless Gaming Mouse"`
	Description *string  `json:"description" example:"High-precision gaming mouse"`
	Price       *float64 `json:"price" binding:"omitempty,gt=0" example:"34.99"`
}
