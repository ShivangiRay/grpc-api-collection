package main

import (
	"net/http"
	"strconv"

	"github.com/ShivangiRay/grpc-api-collection/models"
	"github.com/gin-gonic/gin"
)

// Handler handles HTTP requests for the Product API.
//
// INTERVIEW KNOWLEDGE: Why define a handler struct?
// 1. Dependency Injection (DI): By packaging the repository inside the Handler struct, we avoid using global variables.
//    Global variables make unit testing difficult because state is shared across tests and cannot be easily mocked.
//    With DI, we can inject a mock repository interface during unit tests.
// 2. Pointer Receivers on Handlers: Handler methods (like `(h *Handler) CreateProduct`) use pointer receivers
//    to ensure we refer to the exact same repository instance, keeping memory overhead minimal.
type Handler struct {
	repo *Repository
}

// NewHandler initializes a Handler with a Product repository.
func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

// CreateProduct handles product creation.
//
// INTERVIEW KNOWLEDGE: Swagger / Swag Comments
// Go uses documentation annotations to generate swagger specifications. The `@` lines are parsed by `swag` tool:
// - `@Summary`: A short title for the endpoint.
// - `@Description`: A detailed explanation of the API's behavior.
// - `@Tags`: Categories of endpoints (e.g. products).
// - `@Accept` / `@Produce`: Input/output formats.
// - `@Param`: Defines inputs (in body, path, query). Formatted as: Name, ParamType, DataType, Required, Description.
// - `@Success` / `@Failure`: HTTP response codes and expected response object schemas.
// - `@Router`: The HTTP path and request method.
//
// @Summary      Create a Product
// @Description  Create a new product with the provided name, description, and price.
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        product  body      models.CreateProductInput  true  "Create Product payload"
// @Success      201      {object}  models.Product
// @Failure      400      {object}  map[string]string "Invalid input JSON"
// @Router       /products [post]
func (h *Handler) CreateProduct(c *gin.Context) {
	var input models.CreateProductInput

	// c.ShouldBindJSON binds the request body (JSON) to our input struct.
	// It parses fields based on the `json:"..."` tags, and validates them using `binding:"..."` tags.
	//
	// INTERVIEW KNOWLEDGE: Under the hood, Go uses reflection (`reflect` package) to inspect struct tags at runtime
	// and dynamically populate the struct fields from the incoming JSON body.
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input: " + err.Error()})
		return
	}

	product := h.repo.Create(input)
	c.JSON(http.StatusCreated, product)
}

// GetProduct retrieves a product by ID.
//
// @Summary      Get a Product
// @Description  Get details of a single product using its int64 identifier.
// @Tags         products
// @Produce      json
// @Param        id   path      int  true  "Product ID"
// @Success      200  {object}  models.Product
// @Failure      400  {object}  map[string]string "Invalid ID type"
// @Failure      404  {object}  map[string]string "Product not found"
// @Router       /products/{id} [get]
func (h *Handler) GetProduct(c *gin.Context) {
	// c.Param retrieves route variables (e.g., /products/:id). It always returns a string.
	idStr := c.Param("id")

	// INTERVIEW KNOWLEDGE: Why ParseInt and why 64-bit?
	// `strconv.ParseInt` converts a string to an integer.
	// - Base 10: standard decimal numbers.
	// - BitSize 64: Returns an `int64` result, matching our database entity's ID size.
	// If we used `strconv.Atoi`, it would parse into platform-dependent `int`, which we explicitly avoid.
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format: must be an integer"})
		return
	}

	product, exists := h.repo.GetByID(id)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	c.JSON(http.StatusOK, product)
}

// GetAllProducts retrieves all products.
//
// @Summary      List Products
// @Description  Get list of all active products in the system.
// @Tags         products
// @Produce      json
// @Success      200  {array}   models.Product
// @Router       /products [get]
func (h *Handler) GetAllProducts(c *gin.Context) {
	products := h.repo.GetAll()
	c.JSON(http.StatusOK, products)
}

// UpdateProduct updates selective fields of a product (PATCH).
//
// @Summary      Update a Product
// @Description  Partially update a product. Fields omitted from payload will remain unchanged.
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        id       path      int                        true  "Product ID"
// @Param        product  body      models.UpdateProductInput  true  "Update Product payload"
// @Success      200      {object}  models.Product
// @Failure      400      {object}  map[string]string "Invalid input JSON or ID format"
// @Failure      404      {object}  map[string]string "Product not found"
// @Router       /products/{id} [patch]
func (h *Handler) UpdateProduct(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	var input models.UpdateProductInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input: " + err.Error()})
		return
	}

	product, err := h.repo.Update(id, input)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, product)
}

// DeleteProduct deletes a product by ID.
//
// @Summary      Delete a Product
// @Description  Delete a product permanently using its int64 ID.
// @Tags         products
// @Param        id   path      int  true  "Product ID"
// @Success      204  "No Content - deletion successful"
// @Failure      400  {object}  map[string]string "Invalid ID format"
// @Failure      404  {object}  map[string]string "Product not found"
// @Router       /products/{id} [delete]
func (h *Handler) DeleteProduct(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	deleted := h.repo.Delete(id)
	if !deleted {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	// 204 No Content indicates request succeeded but client does not need to navigate away or get a body response.
	c.Status(http.StatusNoContent)
}
