# Go CRUD Assignment - Product Management API

## Project Description

A simple REST API built with Go for managing a product inventory. Supports full CRUD operations with input validation and PostgreSQL as the database.

## Tech Stack

- **Language:** Go 1.24+
- **Framework:** Gin
- **Database:** PostgreSQL
- **Libraries:**
  - `github.com/gin-gonic/gin` — HTTP web framework
  - `github.com/lib/pq` — PostgreSQL driver
  - `github.com/joho/godotenv` — Load environment variables from `.env`
  - `github.com/swaggo/swag` — Swagger docs generator
  - `github.com/swaggo/gin-swagger` — Swagger UI middleware for Gin
  - `github.com/swaggo/files` — Swagger static files

## Project Structure

```
go-crud-assignment/
├── main.go
├── go.mod
├── go.sum
├── .env
├── postman_collection.json
├── config/
│   └── config.go               # Load environment variables
├── docs/                       # Auto-generated Swagger docs (do not edit)
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── migrations/
│   └── 001_create_products_table.sql
└── internal/
    ├── app/
    │   └── app.go              # Wire up all layers
    ├── routes/
    │   └── routes.go           # Route registration
    ├── handlers/
    │   └── product_handler.go  # HTTP request/response
    ├── services/
    │   └── product_service.go  # Business logic & validation
    ├── repositories/
    │   └── product_repository.go # Database queries
    ├── models/
    │   ├── product_model.go    # Product struct
    │   └── product_request.go  # Request structs
    └── infrastructure/
        └── database.go         # Database connection
```

## How to Run Database

### 1. Start PostgreSQL and create database

```bash
psql -U postgres -c "CREATE DATABASE go_crud_db;"
```

### 2. Run migration

```bash
psql -U postgres -d go_crud_db -f migrations/001_create_products_table.sql
```

## How to Run Application

### 1. Clone the repository

```bash
git clone <your-repo-url>
cd go-crud-assignment
```

### 2. Create `.env` file

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=yourpassword
DB_NAME=go_crud_db
SERVER_PORT=8080
```

### 3. Install dependencies

```bash
go mod tidy
```

### 4. Run the application

```bash
go run main.go
```

Server will start at `http://localhost:8080`

## Swagger UI

After starting the server, open your browser and go to:

```
http://localhost:8080/swagger/index.html
```

You can explore and test all API endpoints directly from the Swagger UI.

### Regenerating Swagger docs

The `docs/` folder is already included in the repository. If you modify handler annotations and need to regenerate:

**1. Install swag CLI:**
```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

> **Windows:** If `swag` is not recognized, use the full path:
> ```powershell
> & "C:\Users\<YourUser>\go\bin\swag.exe" init
> ```

**2. Regenerate docs:**
```bash
swag init
```

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/products` | Create a new product |
| GET | `/products` | Get all products |
| GET | `/products?keyword=abc` | Search products by name |
| GET | `/products/:id` | Get product by ID |
| PUT | `/products/:id` | Update a product |
| DELETE | `/products/:id` | Delete a product |

## Example curl Commands

### Create Product
```bash
curl -X POST http://localhost:8080/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Mechanical Keyboard",
    "description": "Wireless mechanical keyboard",
    "price": 120.50,
    "quantity": 10
  }'
```

### Get All Products
```bash
curl http://localhost:8080/products
```

### Search Products
```bash
curl http://localhost:8080/products?keyword=keyboard
```

### Get Product by ID
```bash
curl http://localhost:8080/products/1
```

### Update Product
```bash
curl -X PUT http://localhost:8080/products/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Updated Keyboard",
    "description": "Updated description",
    "price": 135.00,
    "quantity": 15
  }'
```

### Delete Product
```bash
curl -X DELETE http://localhost:8080/products/1
```

## Validation Rules

| Field | Rules |
|-------|-------|
| `name` | Required, minimum 3 characters |
| `price` | Required, must be greater than 0 |
| `quantity` | Required, must be greater than or equal to 0 |

## Common Errors

| Error | Cause | Solution |
|-------|-------|---------|
| `failed to connect to database` | Wrong DB credentials or PostgreSQL not running | Check `.env` values and ensure PostgreSQL is running |
| `product not found` | ID does not exist in database | Use a valid product ID |
| `name is required` | `name` field is empty or missing | Provide a non-empty name |
| `name must be at least 3 characters` | Name is too short | Use at least 3 characters |
| `price must be greater than 0` | Price is zero or negative | Provide a positive price |
| `quantity must be greater than or equal to 0` | Quantity is negative | Provide a non-negative quantity |
| `invalid id` | ID in URL is not a number | Use a valid integer ID |
