package main

import (
	"log"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	// Swagger dependencies
	_ "github.com/ShivangiRay/grpc-api-collection/rest/echo/docs"
	echoSwagger "github.com/swaggo/echo-swagger"
)

// @title           Product API (Echo)
// @version         1.0
// @description     This is an educational Product REST API server built using the Echo framework.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8081
// @BasePath  /api/v1
// @schemes   http

// CustomValidator wraps the go-playground validator for use in Echo.
//
// INTERVIEW KNOWLEDGE: Why is this needed?
// Unlike Gin, which includes a default validator (go-playground/validator) integrated directly into the binding flow
// (e.g. `ShouldBindJSON`), Echo leaves validation pluggable. To use validation in Echo:
// 1. We define a struct that implements Echo's `Validator` interface (which requires a `Validate(i interface{}) error` method).
// 2. We register this struct on the Echo engine (`e.Validator = ...`).
// 3. Inside handlers, we explicitly call `c.Validate(input)`.
type CustomValidator struct {
	validator *validator.Validate
}

// Validate executes the validator's validation checks on the given struct.
func (cv *CustomValidator) Validate(i interface{}) error {
	if err := cv.validator.Struct(i); err != nil {
		return err
	}
	return nil
}

func main() {
	// Initialize Echo instance
	e := echo.New()

	// Register Middleware
	// - Logger: Formats logs for each incoming HTTP request (method, URI, status, duration).
	// - Recover: Catches any server panics and returns a 500 error instead of letting the process crash.
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Initialize Custom Validator
	e.Validator = &CustomValidator{validator: validator.New()}

	// Initialize Repository and Handlers
	repo := NewRepository()
	h := NewHandler(repo)

	// API Grouping
	v1 := e.Group("/api/v1")
	{
		products := v1.Group("/products")
		{
			products.POST("", h.CreateProduct)
			products.GET("", h.GetAllProducts)
			products.GET("/:id", h.GetProduct)
			products.PATCH("/:id", h.UpdateProduct)
			products.DELETE("/:id", h.DeleteProduct)
		}
	}

	// Register Swagger route
	// Visit http://localhost:8081/swagger/index.html to view interactive API docs
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	log.Println("Echo REST API Server starting on :8081...")
	log.Println("Swagger UI available at: http://localhost:8081/swagger/index.html")

	// Start server on port 8081
	if err := e.Start(":8081"); err != nil {
		log.Fatalf("failed to start echo server: %v", err)
	}
}
