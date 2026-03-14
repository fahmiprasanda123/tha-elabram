package main

import (
	"fmt"
	"log"

	_ "github.com/fahmiprasanda/tha-elabram/docs" // Generate docs package
	"github.com/fahmiprasanda/tha-elabram/internal/handlers"
	"github.com/fahmiprasanda/tha-elabram/pkg/config"
	"github.com/fahmiprasanda/tha-elabram/pkg/database"
	"github.com/fahmiprasanda/tha-elabram/pkg/redis"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title           THA Elabram API
// @version         1.0
// @description     This is a sample server for THA Elabram.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /api/v1

func main() {
	// Initialize Config
	cfg := config.LoadConfig()

	// Initialize Database & Redis
	database.ConnectDB(cfg)
	redis.ConnectRedis(cfg)

	// Initialize Gin
	r := gin.Default()

	// Setup basic route for healthcheck
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"env":    cfg.Port,
		})
	})

	// API Group V1
	v1 := r.Group("/api/v1")
	{
		// Categories
		v1.POST("/categories", handlers.CreateCategory)
		v1.GET("/categories", handlers.GetCategories)
		v1.GET("/categories/:id", handlers.GetCategoryByID)

		// Products
		v1.POST("/products", handlers.CreateProduct)
		v1.GET("/products", handlers.GetProducts)
		v1.GET("/products/:id", handlers.GetProductByID)
		v1.PUT("/products/:id", handlers.UpdateProduct)
		v1.DELETE("/products/:id", handlers.DeleteProduct)

		// Advanced Reports & Dashboards
		v1.GET("/reports/dashboard", handlers.GetDashboardReport)
		v1.GET("/reports/products-sales", handlers.GetProductSales)
		v1.GET("/reports/top-customers", handlers.GetTopCustomers)
		v1.GET("/orders/history", handlers.GetOrderHistory)
	}

	// Swagger Route
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Start server
	log.Printf("Server starting on port %s", cfg.Port)
	if err := r.Run(fmt.Sprintf(":%s", cfg.Port)); err != nil {
		log.Fatalf("Could not start server: %v", err)
	}
}
