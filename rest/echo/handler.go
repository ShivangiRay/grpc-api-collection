package main

import (
	"net/http"
	"strconv"

	"github.com/ShivangiRay/grpc-api-collection/models"
	"github.com/labstack/echo/v4"
)

// Handler handles HTTP requests for the Product API in Echo.
//
// INTERVIEW KNOWLEDGE: Echo vs Gin Handler Signature
// 1. Return Type: Echo handler functions MUST return an `error`. This allows Echo's centralized error handler
//    to catch and format responses uniformly. Gin handlers return nothing (`void`).
// 2. Context Interface: Echo uses `echo.Context` (an interface), making it easier to mock in tests.
//    Gin uses `*gin.Context` (a concrete struct pointer), which can be more complex to mock without running the routing stack.
type Handler struct {
	repo *Repository
}

// NewHandler initializes a Handler with a Product repository.
func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

// CreateProduct handles product creation.
//
// @Summary      Create a Product
// @Description  Create a new product with the provided name, description, and price using Echo.
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        product  body      models.CreateProductInput  true  "Create Product payload"
// @Success      201      {object}  models.Product
// @Failure      400      {object}  map[string]string "Invalid input JSON"
// @Router       /products [post]
func (h *Handler) CreateProduct(c echo.Context) error {
	var input models.CreateProductInput

	// c.Bind binds the request body (JSON, XML, or Form) to our input struct.
	// Unlike Gin, which has separate methods like BindJSON/BindXML, Echo handles binding polymorphically.
	if err := c.Bind(&input); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid input: "+err.Error())
	}

	// c.Validate runs validation checks.
	// Under the hood, we will register the go-playground/validator in main.go.
	if err := c.Validate(&input); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Validation failed: "+err.Error())
	}

	product := h.repo.Create(input)
	return c.JSON(http.StatusCreated, product)
}

// GetProduct retrieves a product by ID.
//
// @Summary      Get a Product
// @Description  Get details of a single product using its int64 identifier in Echo.
// @Tags         products
// @Produce      json
// @Param        id   path      int  true  "Product ID"
// @Success      200  {object}  models.Product
// @Failure      400  {object}  map[string]string "Invalid ID type"
// @Failure      404  {object}  map[string]string "Product not found"
// @Router       /products/{id} [get]
func (h *Handler) GetProduct(c echo.Context) error {
	idStr := c.Param("id")

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid ID format")
	}

	product, exists := h.repo.GetByID(id)
	if !exists {
		return echo.NewHTTPError(http.StatusNotFound, "Product not found")
	}

	return c.JSON(http.StatusOK, product)
}

// GetAllProducts retrieves all products.
//
// @Summary      List Products
// @Description  Get list of all active products in the system.
// @Tags         products
// @Produce      json
// @Success      200  {array}   models.Product
// @Router       /products [get]
func (h *Handler) GetAllProducts(c echo.Context) error {
	products := h.repo.GetAll()
	return c.JSON(http.StatusOK, products)
}

// UpdateProduct updates selective fields of a product (PATCH).
//
// @Summary      Update a Product
// @Description  Partially update a product using Echo. Fields omitted from payload will remain unchanged.
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        id       path      int                        true  "Product ID"
// @Param        product  body      models.UpdateProductInput  true  "Update Product payload"
// @Success      200      {object}  models.Product
// @Failure      400      {object}  map[string]string "Invalid input JSON or ID format"
// @Failure      404      {object}  map[string]string "Product not found"
// @Router       /products/{id} [patch]
func (h *Handler) UpdateProduct(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid ID format")
	}

	var input models.UpdateProductInput
	if err := c.Bind(&input); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid input: "+err.Error())
	}

	if err := c.Validate(&input); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Validation failed: "+err.Error())
	}

	product, err := h.repo.Update(id, input)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	}

	return c.JSON(http.StatusOK, product)
}

// DeleteProduct deletes a product by ID.
//
// @Summary      Delete a Product
// @Description  Delete a product permanently using its int64 ID in Echo.
// @Tags         products
// @Param        id   path      int  true  "Product ID"
// @Success      204  "No Content - deletion successful"
// @Failure      400  {object}  map[string]string "Invalid ID format"
// @Failure      404  {object}  map[string]string "Product not found"
// @Router       /products/{id} [delete]
func (h *Handler) DeleteProduct(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid ID format")
	}

	deleted := h.repo.Delete(id)
	if !deleted {
		return echo.NewHTTPError(http.StatusNotFound, "Product not found")
	}

	return c.NoContent(http.StatusNoContent)
}
