# ELABRAM Take-Home Assignment - REST API

This repository contains a REST API built with Go (Golang) using the Gin framework, MySQL, and Redis, all orchestrated via Docker Compose.

## 🚀 Features implemented
1. **REST API Development**: Complete CRUD operations for `Products` and `Categories`.
2. **API Documentation**: Interactive documentation using **Swagger (OpenAPI 3.0)**.
3. **Advanced API Optimization**:
   - Offset-based Pagination, Filtering (name, category, price, stock), and dynamic Sorting for Products.
   - Redis Caching for dashboard reports.
   - Background concurrency using `golang.org/x/sync/errgroup` for aggregating metrics (Total Products, Total Stock, Average Price).
4. **Complex MySQL Query Optimization**:
   - `GET /api/v1/reports/products-sales`: Uses specialized explicit JOINs.
   - `GET /api/v1/reports/top-customers`: Uses GROUP BY and aggregations to get the top 10 customers based on spending.
   - `GET /api/v1/orders/history`: Fetches nested Order History using Eager Loading `Preload` to inherently bypass the **N+1 problem**.

## 🛠 Prerequisites
- Docker Engine & Docker Compose

## 🐳 Setup & Run Instructions

1. **Clone the repository**

2. **Run with Docker Compose**
    ```bash
    docker compose up --build -d
    ```
    This will start 3 containers:
    - `api`: The Go Gin application on port `8080`.
    - `mysql`: MySQL Database on port `3306`.
    - `redis`: Redis server on port `6379`.

3. **Verify Healthcheck**
    ```bash
    curl http://localhost:8080/health
    ```

## 📖 API Documentation (Swagger)

Once the server is running, you can access the interactive Swagger UI to test the endpoints:

**URL**: [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)

### Regenerating Documentation
If you modify the Swagger annotations in the code, regenerate the docs using:
```bash
go run github.com/swaggo/swag/cmd/swag@latest init -g cmd/server/main.go --parseDependency --parseInternal
```

## 🧪 Testing

To run unit tests:
```bash
go test ./... -v
```

## 📚 API Endpoints Collection
### Products
- `POST /api/v1/products`
- `GET /api/v1/products?page=1&limit=10&min_price=10&sort_by=price&sort_order=desc`
- `GET /api/v1/products/:id`
- `PUT /api/v1/products/:id`
- `DELETE /api/v1/products/:id`

### Categories
- `POST /api/v1/categories`
- `GET /api/v1/categories`
- `GET /api/v1/categories/:id`

### Reports & Optimization
- `GET /api/v1/reports/dashboard` _(Uses Redis + Goroutines)_
- `GET /api/v1/reports/products-sales`
- `GET /api/v1/reports/top-customers`
- `GET /api/v1/orders/history`

