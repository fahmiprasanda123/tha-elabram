package handlers

import (
	"net/http"
	"strconv"

	"github.com/fahmiprasanda/tha-elabram/internal/models"
	"github.com/fahmiprasanda/tha-elabram/pkg/database"
	"github.com/gin-gonic/gin"
)

// CreateProduct godoc
// @Summary      Create a new product
// @Description  Create a new product with the given details
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        product  body      models.Product  true  "Product Request body"
// @Success      201      {object}  models.Product
// @Failure      400      {object}  map[string]interface{}
// @Failure      500      {object}  map[string]interface{}
// @Router       /products [post]
func CreateProduct(c *gin.Context) {
	var product models.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload: " + err.Error()})
		return
	}

	if err := database.DB.Create(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create product"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": product})
}

// GetProducts godoc
// @Summary      Get all products
// @Description  Retrieve a list of all products with pagination and filtering
// @Tags         products
// @Produce      json
// @Param        page         query  int     false  "Page number"    default(1)
// @Param        limit        query  int     false  "Page size"      default(10)
// @Param        name         query  string  false  "Filter by name"
// @Param        category_id  query  int     false  "Filter by category ID"
// @Param        min_price    query  number  false  "Minimum price"
// @Param        max_price    query  number  false  "Maximum price"
// @Param        min_stock    query  int     false  "Minimum stock quantity"
// @Param        sort_by      query  string  false  "Sort field"     default(created_at) Enums(name, price, stock_quantity, created_at)
// @Param        sort_order   query  string  false  "Sort order"     default(desc) Enums(asc, desc)
// @Success      200          {object}  map[string]interface{}
// @Failure      500          {object}  map[string]interface{}
// @Router       /products [get]
func GetProducts(c *gin.Context) {
	// Pagination parameters
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "10")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	var products []models.Product
	var total int64

	// Filtering
	query := database.DB.Model(&models.Product{})
	if name := c.Query("name"); name != "" {
		query = query.Where("name LIKE ?", "%"+name+"%")
	}
	if categoryStr := c.Query("category_id"); categoryStr != "" {
		if categoryID, err := strconv.Atoi(categoryStr); err == nil {
			query = query.Where("category_id = ?", categoryID)
		}
	}
	if minPriceStr := c.Query("min_price"); minPriceStr != "" {
		if minPrice, err := strconv.ParseFloat(minPriceStr, 64); err == nil {
			query = query.Where("price >= ?", minPrice)
		}
	}
	if maxPriceStr := c.Query("max_price"); maxPriceStr != "" {
		if maxPrice, err := strconv.ParseFloat(maxPriceStr, 64); err == nil {
			query = query.Where("price <= ?", maxPrice)
		}
	}
	if minStockStr := c.Query("min_stock"); minStockStr != "" {
		if minStock, err := strconv.Atoi(minStockStr); err == nil {
			query = query.Where("stock_quantity >= ?", minStock)
		}
	}

	// Sorting
	sortBy := c.DefaultQuery("sort_by", "created_at")
	sortOrder := c.DefaultQuery("sort_order", "desc")
	
	allowedSortFields := map[string]bool{"name": true, "price": true, "stock_quantity": true, "created_at": true}
	if !allowedSortFields[sortBy] {
		sortBy = "created_at"
	}
	if sortOrder != "asc" && sortOrder != "desc" {
		sortOrder = "desc"
	}
	
	query = query.Order(sortBy + " " + sortOrder)

	// Count total records (after filters)
	query.Count(&total)

	// Fetch paginated data
	if err := query.Preload("Category").Limit(limit).Offset(offset).Find(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch products"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": products,
		"meta": gin.H{
			"total": total,
			"page":  page,
			"limit": limit,
		},
	})
}

// GetProductByID godoc
// @Summary      Get product by ID
// @Description  Retrieve a single product by its ID
// @Tags         products
// @Produce      json
// @Param        id   path      int  true  "Product ID"
// @Success      200  {object}  models.Product
// @Failure      404  {object}  map[string]interface{}
// @Router       /products/{id} [get]
func GetProductByID(c *gin.Context) {
	id := c.Param("id")
	var product models.Product

	if err := database.DB.Preload("Category").First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": product})
}

// UpdateProduct godoc
// @Summary      Update a product
// @Description  Update details of an existing product
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        id   path      int  true   "Product ID"
// @Param        updateData  body      map[string]interface{}  true  "Update Data"
// @Success      200  {object}  models.Product
// @Failure      400  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /products/{id} [put]
func UpdateProduct(c *gin.Context) {
	id := c.Param("id")
	var product models.Product

	if err := database.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	var updateData struct {
		Name          *string  `json:"name"`
		Description   *string  `json:"description"`
		Price         *float64 `json:"price"`
		CategoryID    *uint    `json:"category_id"`
		StockQuantity *int     `json:"stock_quantity"`
		IsActive      *bool    `json:"is_active"`
	}

	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload: " + err.Error()})
		return
	}

	if updateData.Name != nil {
		product.Name = *updateData.Name
	}
	if updateData.Description != nil {
		product.Description = *updateData.Description
	}
	if updateData.Price != nil {
		product.Price = *updateData.Price
	}
	if updateData.CategoryID != nil {
		product.CategoryID = *updateData.CategoryID
	}
	if updateData.StockQuantity != nil {
		product.StockQuantity = *updateData.StockQuantity
	}
	if updateData.IsActive != nil {
		product.IsActive = *updateData.IsActive
	}

	if err := database.DB.Save(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update product"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": product})
}

// DeleteProduct godoc
// @Summary      Delete a product
// @Description  Delete an existing product by its ID
// @Tags         products
// @Produce      json
// @Param        id   path      int  true  "Product ID"
// @Success      200  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /products/{id} [delete]
func DeleteProduct(c *gin.Context) {
	id := c.Param("id")
	var product models.Product

	if err := database.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	if err := database.DB.Delete(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete product"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Product successfully deleted"})
}
