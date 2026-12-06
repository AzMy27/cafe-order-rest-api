# KopiKu — Café Order REST API

A Clean Architecture RESTful API for a café ordering system built with **Go**, **Echo**, **PostgreSQL**, and **GORM**. The service handles JWT-based user authentication, menu browsing, persistent shopping carts with ownership validation, transactional order checkout with atomic stock management, structured logging, and mocked HTTP handler unit tests.

---

## Key Features

- **Authentication & Authorization**: User registration and login with `bcrypt` password hashing and stateless JWT authentication (`AuthMiddleware`).
- **Menu Catalog**: Browse café menus with optional category filtering (`?category=...`) and single-item lookup.
- **Shopping Cart Management**: Add items with real-time stock validation, automatic quantity merging for existing cart items, and ownership-protected item removal (`403 Forbidden` for non-owners).
- **Atomic Order Checkout**: Executes checkout inside a GORM `db.Transaction` to validate and decrement stock, create `orders` and `order_items`, and clear the user's cart with automatic rollback on failure.
- **Relational Eager Loading**: Retrieves order history with preloaded line items and menu details (`Preload("Items.Menu")`).
- **Centralized Error Handling & Logging**: Sentinel domain errors mapped consistently via Echo's `NewHTTPErrorHandler`, paired with structured request logging using `Logrus`.
- **Unit Testing with Mocks**: Isolated handler-layer tests using `net/http/httptest` and `testify/mock` (`MockDataRepo`).

---

## Tech Stack

- **Language**: Go
- **Web Framework**: [Echo v4](https://github.com/labstack/echo) (`github.com/labstack/echo/v4`)
- **Database & ORM**: PostgreSQL + [GORM](https://gorm.io/) (`gorm.io/gorm`, `gorm.io/driver/postgres`)
- **Authentication & Security**: [golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt), `golang.org/x/crypto/bcrypt`
- **Logging**: [Logrus](https://github.com/sirupsen/logrus)
- **Testing**: [Testify](https://github.com/stretchr/testify) (`assert`, `mock`) & `net/http/httptest`

---

## Project Architecture

Structured following Clean Architecture separation of concerns across handler, usecase, repository, middleware, and model layers:

```text
.
├── cmd/
│   └── main.go                       # Application entrypoint, DI wiring, route registration
├── config/
│   └── database.go                   # PostgreSQL GORM initialization (DB_DSN)
├── internal/
│   ├── handler/
│   │   └── data_handler_test.go      # HTTP handler unit tests with MockDataRepo & httptest
│   ├── middleware/
│   │   └── middleware.go             # LogrusLogger, AuthMiddleware (JWT), NewHTTPErrorHandler
│   ├── model/
│   │   ├── errors.go                 # Sentinel error definitions
│   │   └── http/
│   │       └── data.go               # Request & response DTOs
│   ├── repository/
│   │   └── data_repository.go        # GORM queries, preloads, and checkout transactions
│   └── usecase/
│       └── data_usecase.go           # Business logic, auth tokens, ownership & stock checks
├── ddl.sql                           # PostgreSQL schema & initial menu seed data
└── go.mod                            # Go module (latihan-api)
```

---

## Database Schema

Defined in [`ddl.sql`](./ddl.sql):

- `users` — Registered customer accounts and credentials
- `menus` — Café menu items, categories, prices, and available stock (seeded with 4 sample menus)
- `carts` — Per-user cart items referencing `users` and `menus`
- `orders` — Order headers referencing `users`
- `order_items` — Order line items referencing `orders` and `menus`

---

## Getting Started

### Prerequisites

- Go (project uses Go `1.27.1` in `go.mod`)
- PostgreSQL

### 1. Database Setup

Create a PostgreSQL database and apply the schema and seed data:

```bash
psql -U postgres -d your_db_name -f ddl.sql
```

### 2. Environment Variables

Create a `.env` file in the project root (excluded from Git via `.gitignore`):

```env
DB_DSN=postgres://postgres:password@localhost:5432/your_db_name?sslmode=disable
JWT_SECRET=your_super_secret_key
PORT=8080
```

> `PORT` is optional and defaults to `8080`.

### 3. Run the Server

```bash
go mod tidy
go run cmd/main.go
```

---

## Running Unit Tests

Handler tests run without requiring a live PostgreSQL instance by mocking the repository layer (`MockDataRepo`):

```bash
go test -v ./...
```

Covered test cases in `internal/handler/data_handler_test.go`:
- `TestGetMenuByID_Success`
- `TestGetMenuByID_NotFound`
- `TestRegister_InvalidJSON`

---

## API Endpoints

### Public Endpoints

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `POST` | `/users/register` | Register a new customer account |
| `POST` | `/users/login` | Authenticate user and receive JWT token |

### Protected Endpoints (Bearer JWT Required)

Include header: `Authorization: Bearer <token>`

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/menus` | List all menus (supports `?category=...` query filter) |
| `GET` | `/menus/:id` | Get menu detail by ID |
| `GET` | `/carts` | View current user's cart items |
| `POST` | `/carts` | Add item to cart (validates stock & merges quantity if item exists) |
| `DELETE` | `/carts/:id` | Remove item from cart (enforces item ownership) |
| `POST` | `/orders` | Checkout cart atomically (`db.Transaction`: check & deduct stock, create order + items, clear cart) |
| `GET` | `/orders` | List user's order history with preloaded items and menu details |

---

## Error Response Contract

All sentinel errors are handled consistently by `NewHTTPErrorHandler`:

| HTTP Status | Sentinel Error | Description |
| :--- | :--- | :--- |
| `400 Bad Request` | `ErrInvalidInput` | Invalid JSON payload, validation failure, empty cart, or insufficient stock |
| `401 Unauthorized` | `ErrInvalidCredential` / `ErrUnauthorized` | Invalid login credentials or missing/invalid JWT token |
| `403 Forbidden` | `ErrForbidden` | Attempting to access or delete another user's resource |
| `404 Not Found` | `ErrNotFound` | Requested menu or cart item does not exist |
| `500 Internal Server Error` | — | Unexpected server or database error |
