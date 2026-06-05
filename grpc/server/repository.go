package main

import (
	"errors"
	"sync"
	"time"

	"github.com/ShivangiRay/grpc-api-collection/models"
)

// Repository manages our in-memory Product data store for the gRPC server.
//
// INTERVIEW KNOWLEDGE: Microservice Isolation
// Notice that the backend gRPC server has its own in-memory database repository. In a real-world microservices
// architecture, the REST servers (or API Gateways) do NOT share the database directly with the gRPC server.
// Instead, the REST APIs will query the gRPC server via network calls, and only the gRPC server interacts
// with the database. This enforces loose coupling and strict service boundaries.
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

// Create inserts a new product.
func (r *Repository) Create(name string, description string, price float64) models.Product {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	p := models.Product{
		ID:          r.nextID,
		Name:        name,
		Description: description,
		Price:       price,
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
func (r *Repository) Update(id int64, name *string, description *string, price *float64) (models.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	p, exists := r.products[id]
	if !exists {
		return models.Product{}, errors.New("product not found")
	}

	if name != nil {
		p.Name = *name
	}
	if description != nil {
		p.Description = *description
	}
	if price != nil {
		p.Price = *price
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
