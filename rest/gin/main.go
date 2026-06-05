package main

import (
	"log"

	"github.com/gin-gonic/gin"

	// Swagger dependencies
	// Note: We import the blank identifier '_' to trigger the init() function in the generated docs package,
	// which registers the Swagger JSON schema with the swagger UI middleware.
	_ "github.com/ShivangiRay/grpc-api-collection/rest/gin/docs"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title           Product API (Gin)
// @version         1.0
// @description     This is an educational Product REST API server built using the Gin framework.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /api/v1
// @schemes   http

// INTERVIEW KNOWLEDGE: Why Gin?
// 1. Performance: Gin utilizes a custom version of `httprouter`, a radix tree-based routing library, which is incredibly
//    fast and has zero dynamic memory allocations during routing decisions.
// 2. Middleware Support: Easy chaining of interceptors (logger, crash recovery, CORS, auth) using `router.Use()`.
// 3. JSON Validation: Built-in integration with `go-playground/validator` using `c.ShouldBindJSON` makes payload
//    validation straightforward.
func main() {
	// Initialize the Gin engine with default middleware (Logger and Recovery).
	// Recovery middleware catches any panic and writes a 500 error if something crashes, avoiding server termination.
	r := gin.Default()

	// Initialize dependencies
	repo := NewRepository()
	h := NewHandler(repo)

	// API Version 1 Grouping
	// Groups are useful for API versioning and applying middlewares to specific scopes (e.g. auth-protected routes).
	v1 := r.Group("/api/v1")
	{
		products := v1.Group("/products")
		{
			products.POST("", h.CreateProduct)       // POST /api/v1/products (Create)
			products.GET("", h.GetAllProducts)       // GET /api/v1/products (List all)
			products.GET("/:id", h.GetProduct)       // GET /api/v1/products/:id (Get one)
			products.PATCH("/:id", h.UpdateProduct)   // PATCH /api/v1/products/:id (Partial update)
			products.DELETE("/:id", h.DeleteProduct) // DELETE /api/v1/products/:id (Delete)
		}
	}

	// Register the Swagger UI endpoint.
	// This serves the interactive HTML/JS Swagger UI page from embedded assets.
	// You can visit it in the browser at http://localhost:8080/swagger/index.html
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	log.Println("Gin REST API Server starting on :8080...")
	log.Println("Swagger UI available at: http://localhost:8080/swagger/index.html")

	// Start listening and serving on 0.0.0.0:8080
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("failed to start gin server: %v", err)
	}
}
