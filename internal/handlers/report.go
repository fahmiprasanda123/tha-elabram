package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/fahmiprasanda/tha-elabram/internal/models"
	"github.com/fahmiprasanda/tha-elabram/pkg/database"
	"github.com/fahmiprasanda/tha-elabram/pkg/redis"
	"github.com/gin-gonic/gin"
	"golang.org/x/sync/errgroup"
)

type DashboardReport struct {
	TotalProducts int64   `json:"total_products"`
	TotalStock    int64   `json:"total_stock"`
	AveragePrice  float64 `json:"average_price"`
}

// GetDashboardReport godoc
// @Summary      Get dashboard report
// @Description  Retrieve high-level dashboard metrics (Total Products, Stock, Average Price)
// @Tags         reports
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /reports/dashboard [get]
func GetDashboardReport(c *gin.Context) {
	cacheKey := "dashboard_report"

	// Try fetching from Redis cache first
	if cachedResult, err := redis.GetCache(cacheKey); err == nil && cachedResult != "" {
		var report DashboardReport
		if json.Unmarshal([]byte(cachedResult), &report) == nil {
			c.JSON(http.StatusOK, gin.H{
				"meta": gin.H{"source": "cache"},
				"data": report,
			})
			return
		}
	}

	// Use Goroutines to fetch aggregations concurrently
	var report DashboardReport
	g, _ := errgroup.WithContext(c.Request.Context())

	// Total Products
	g.Go(func() error {
		return database.DB.Table("products").Where("deleted_at IS NULL").Count(&report.TotalProducts).Error
	})

	// Total Stock
	g.Go(func() error {
		return database.DB.Table("products").Where("deleted_at IS NULL").Select("COALESCE(SUM(stock_quantity), 0)").Scan(&report.TotalStock).Error
	})

	// Average Price
	g.Go(func() error {
		return database.DB.Table("products").Where("deleted_at IS NULL").Select("COALESCE(AVG(price), 0)").Scan(&report.AveragePrice).Error
	})

	// Wait for all aggregations to finish
	if err := g.Wait(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate report"})
		return
	}

	// Cache the result in Redis for 5 minutes
	if reportJSON, err := json.Marshal(report); err == nil {
		if err := redis.SetCache(cacheKey, string(reportJSON), 5*time.Minute); err != nil {
			log.Printf("Failed to set cache: %v", err)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"meta": gin.H{"source": "database"},
		"data": report,
	})
}

// GetProductSales retrieves advanced query combining products, categories and order items (N+1 avoidance)
// GetProductSales godoc
// @Summary      Get product sales report
// @Description  Retrieve sales metrics for products
// @Tags         reports
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /reports/products-sales [get]
func GetProductSales(c *gin.Context) {
	// Optimized raw SQL query with explicit Joins
	type ProductSaleResult struct {
		ProductID          uint    `json:"product_id"`
		ProductName        string  `json:"product_name"`
		CategoryName       string  `json:"category_name"`
		TotalSoldQuantity  int     `json:"total_sold_quantity"`
	}

	var results []ProductSaleResult

	query := `
		SELECT 
			p.id AS product_id, 
			p.name AS product_name, 
			c.name AS category_name, 
			COALESCE(SUM(oi.quantity), 0) AS total_sold_quantity
		FROM 
			products p
		JOIN 
			categories c ON p.category_id = c.id
		LEFT JOIN 
			order_items oi ON p.id = oi.product_id
		GROUP BY 
			p.id, p.name, c.name
	`

	if err := database.DB.Raw(query).Scan(&results).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch sales data"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": results})
}

// GetTopCustomers retrieves advanced query for top 10 customers based on spending
// GetTopCustomers godoc
// @Summary      Get top customers report
// @Description  Retrieve the top 10 customers based on spending
// @Tags         reports
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /reports/top-customers [get]
func GetTopCustomers(c *gin.Context) {
	type TopCustomerResult struct {
		CustomerID uint    `json:"customer_id"`
		CustomerName string  `json:"customer_name"`
		Email        string  `json:"email"`
		TotalSpent   float64 `json:"total_spent"`
	}

	var results []TopCustomerResult

	query := `
		SELECT 
			c.id AS customer_id, 
			c.name AS customer_name, 
			c.email, 
			COALESCE(SUM(o.total_price), 0) AS total_spent
		FROM 
			customers c
		JOIN 
			orders o ON c.id = o.customer_id
		GROUP BY 
			c.id, c.name, c.email
		ORDER BY 
			total_spent DESC
		LIMIT 10
	`

	if err := database.DB.Raw(query).Scan(&results).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch top customers data"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": results})
}

// GetOrderHistory retrieves nested order history without N+1 problem (Eager loading)
// GetOrderHistory godoc
// @Summary      Get order history
// @Description  Retrieve complete order history including items
// @Tags         orders
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /orders/history [get]
func GetOrderHistory(c *gin.Context) {
	var orders []models.Order

	// Note: Preload("OrderItems.Product") allows us to fetch everything with only 3 queries total instead of N+1
	if err := database.DB.Preload("Customer").Preload("OrderItems").Preload("OrderItems.Product").Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch order history"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": orders})
}
