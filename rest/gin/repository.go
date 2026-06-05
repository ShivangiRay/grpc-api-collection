package main

import (
	"errors"
	"sync"
	"time"

	"github.com/ShivangiRay/grpc-api-collection/models"
)

// Repository manages our in-memory Product data store in a thread-safe manner.
//
// INTERVIEW KNOWLEDGE: Why do we use sync.RWMutex here? (Concurrency)
// 1. Go's net/http server (which Gin runs on) automatically spawns a new goroutine for every incoming HTTP request.
// 2. Go maps are NOT thread-safe. If multiple goroutines attempt to read and write to a map concurrently,
//    the Go runtime will crash with: "fatal error: concurrent map read and map write".
// 3. To prevent this, we use `sync.RWMutex`. A Reader-Writer Mutex allows:
//    - Multiple goroutines to read the map concurrently (using `RLock()` / `RUnlock()`).
//    - Only one goroutine to write to the map at a time (using `Lock()` / `Unlock()`), blocking all reads and writes.
//    This fits most REST APIs which are read-heavy, yielding much higher throughput than a standard `sync.Mutex`.
//
// INTERVIEW KNOWLEDGE: Why are the receiver methods defined on pointers `(r *Repository)`?
// 1. Mutex Copying: If we used a value receiver `(r Repository)`, Go would copy the Repository struct by value
//    on every method invocation. Copying a mutex is a critical bug because it duplicates the lock state,
//    rendering the locking mechanism completely ineffective and causing race conditions or deadlocks.
// 2. State Mutability: Pointer receivers allow the methods to modify the actual fields inside the Repository
//    (like the `products` map and the `nextID` counter). A value receiver would modify a copy, and updates would be lost.
// 3. Efficiency: Passing a pointer (8 bytes) is much faster and uses less memory than copying the entire struct
//    data payload on every method call.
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
	r.mu.Lock() // Acquire exclusive write lock
	defer r.mu.Unlock() // Ensure unlock runs when function exits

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
	r.nextID++ // Increment ID sequence safely under the lock
	return p
}

// GetByID retrieves a product by its ID.
// It returns the product and a boolean indicating if it was found.
func (r *Repository) GetByID(id int64) (models.Product, bool) {
	r.mu.RLock() // Acquire read lock (allows concurrent reads)
	defer r.mu.RUnlock()

	p, exists := r.products[id]
	return p, exists
}

// GetAll retrieves all products currently in the store.
func (r *Repository) GetAll() []models.Product {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]models.Product, 0, len(r.products))
	for _, p := range r.products {
		list = append(list, p)
	}
	return list
}

// Update patches an existing product with optional fields.
// It returns the updated product, or an error if not found.
func (r *Repository) Update(id int64, input models.UpdateProductInput) (models.Product, error) {
	r.mu.Lock() // Acquire write lock since we are modifying state
	defer r.mu.Unlock()

	p, exists := r.products[id]
	if !exists {
		return models.Product{}, errors.New("product not found")
	}

	// Apply partial updates if they are not nil (field was sent in JSON payload)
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

// Delete removes a product by its ID.
// It returns true if the product existed and was deleted, false otherwise.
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
