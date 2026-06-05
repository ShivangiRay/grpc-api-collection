package main

import (
	"errors"
	"sync"
	"time"

	"github.com/ShivangiRay/grpc-api-collection/models"
)

// Repository manages our in-memory Product data store in a thread-safe manner.
//
// INTERVIEW KNOWLEDGE: Framework Decoupling
// Notice that this repository code is functionally identical to the repository code under the `gin` folder.
// This is a key design pattern in professional software engineering (like Clean Architecture or Hexagonal Architecture).
// By keeping the repository layer completely independent of the web framework (Gin/Echo/gRPC), we can:
// 1. Swap web frameworks without touching database/domain logic.
// 2. Write cleaner unit tests.
// 3. Keep database code focused solely on database transactions and data consistency.
type Repository struct {
	mu       sync.RWMutex
	products map[int64]models.Product
	nextID   int64
}

// NewRepository initializes a new in-memory Product repository.
func NewRepository() *Repository {
	return &Repository{
		products: make(map[int64]models.Product),
		nextID:   1,
	}
}

// Create inserts a new product into the database and returns it.
func (r *Repository) Create(input models.CreateProductInput) models.Product {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	p := models.Product{
		ID:          r.nextID,
		Name:        input.Name,
		Description: input.Description,
		Price:       input.Price,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	r.products[p.ID] = p
	r.nextID++
	return p
}

// GetByID retrieves a product by its ID.
func (r *Repository) GetByID(id int64) (models.Product, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, exists := r.products[id]
	return p, exists
}

// GetAll retrieves all products.
func (r *Repository) GetAll() []models.Product {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]models.Product, 0, len(r.products))
	for _, p := range r.products {
		list = append(list, p)
	}
	return list
}

// Update patches an existing product.
func (r *Repository) Update(id int64, input models.UpdateProductInput) (models.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	p, exists := r.products[id]
	if !exists {
		return models.Product{}, errors.New("product not found")
	}

	if input.Name != nil {
		p.Name = *input.Name
	}
	if input.Description != nil {
		p.Description = *input.Description
	}
	if input.Price != nil {
		p.Price = *input.Price
	}
	p.UpdatedAt = time.Now()

	r.products[id] = p
	return p, nil
}

// Delete removes a product by ID.
func (r *Repository) Delete(id int64) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, exists := r.products[id]
	if !exists {
		return false
	}

	delete(r.products, id)
	return true
}
