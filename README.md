# NEXUS — RESTful E-Commerce Backend in Go

A fully-featured e-commerce platform built with **Go (Golang)** — no framework, no external DB required. Runs out of the box with an in-memory store and a polished single-page frontend.

---

## 📁 Project Structure

```
ecommerce/
├── cmd/
│   └── server/
│       └── main.go          # Entry point, router setup
├── internal/
│   ├── models/
│   │   └── models.go        # Data models & DTOs
│   ├── database/
│   │   └── store.go         # Thread-safe in-memory store + seed data
│   ├── middleware/
│   │   └── auth.go          # JWT auth & admin middleware
│   └── handlers/
│       ├── auth.go          # Register, Login, Me
│       ├── products.go      # CRUD products, categories
│       ├── cart.go          # Cart management
│       ├── orders.go        # Order lifecycle
│       └── reviews.go       # Product reviews
├── frontend/
│   └── index.html           # Full SPA (vanilla JS, no build step)
├── go.mod
└── README.md
```

---

## 🚀 Quick Start

### Prerequisites
- Go 1.21+ ([golang.org/dl](https://golang.org/dl/))

### Run

```bash
cd ecommerce
go mod tidy          # Download dependencies
go run ./cmd/server  # Start server
```

Open **http://localhost:8080** in your browser.

---

## 🔐 Demo Credentials

| Role     | Email                | Password   |
|----------|----------------------|------------|
| Admin    | admin@store.com      | admin123   |
| Customer | john@example.com     | user123    |

---

## 📡 REST API Reference

**Base URL:** `http://localhost:8080/api/v1`

All responses follow:
```json
{ "success": true/false, "message": "...", "data": { ... } }
```

### Authentication

| Method | Endpoint           | Description       | Auth |
|--------|--------------------|-------------------|------|
| POST   | /auth/register     | Register new user | ❌    |
| POST   | /auth/login        | Login → JWT token | ❌    |
| GET    | /auth/me           | Get current user  | ✅    |

**Register:**
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Jane","email":"jane@test.com","password":"secret123"}'
```

**Login:**
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"john@example.com","password":"user123"}'
```

---

### Products

| Method | Endpoint                     | Description              | Auth |
|--------|------------------------------|--------------------------|------|
| GET    | /products                    | List products (paginated)| ❌    |
| GET    | /products?category=Electronics | Filter by category     | ❌    |
| GET    | /products?search=keyboard    | Search products          | ❌    |
| GET    | /products/{id}               | Get single product       | ❌    |
| GET    | /products/categories         | List all categories      | ❌    |
| POST   | /admin/products              | Create product           | 👑 Admin |
| PUT    | /admin/products/{id}         | Update product           | 👑 Admin |
| DELETE | /admin/products/{id}         | Delete product           | 👑 Admin |

**Pagination:** `?page=1&per_page=10`

---

### Cart

| Method | Endpoint              | Description           | Auth |
|--------|-----------------------|-----------------------|------|
| GET    | /cart                 | Get cart + total      | ✅    |
| POST   | /cart                 | Add item to cart      | ✅    |
| PUT    | /cart/{product_id}    | Update item quantity  | ✅    |
| DELETE | /cart/{product_id}    | Remove item from cart | ✅    |

**Add to cart:**
```bash
curl -X POST http://localhost:8080/api/v1/cart \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"product_id":"PRODUCT_UUID","quantity":2}'
```

---

### Orders

| Method | Endpoint                       | Description           | Auth |
|--------|--------------------------------|-----------------------|------|
| POST   | /orders                        | Place order from cart | ✅    |
| GET    | /orders                        | My order history      | ✅    |
| GET    | /orders/{id}                   | Get specific order    | ✅    |
| GET    | /admin/orders                  | All orders            | 👑    |
| PUT    | /admin/orders/{id}/status      | Update order status   | 👑    |

**Order statuses:** `pending → processing → shipped → delivered` (or `cancelled`)

**Place order:**
```bash
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"address":"123 Main St, Pune, MH 411001"}'
```

---

### Reviews

| Method | Endpoint                    | Description            | Auth |
|--------|-----------------------------|------------------------|------|
| GET    | /products/{id}/reviews      | Get product reviews    | ❌    |
| POST   | /products/{id}/reviews      | Add review (1–5 stars) | ✅    |

---

## 🏗️ Architecture

```
Client (Browser)
    │
    ▼
HTTP Server (net/http + gorilla/mux)
    │
    ├── CORS Middleware (rs/cors)
    ├── Logging Middleware
    │
    ├── Public Routes → Handlers
    ├── Auth Routes → JWT Middleware → Handlers
    └── Admin Routes → JWT + Admin Middleware → Handlers
                              │
                              ▼
                    In-Memory Store (sync.RWMutex)
                    ├── Users map
                    ├── Products map
                    ├── CartItems map
                    └── Orders / Reviews maps
```

### Key Design Decisions

- **No external dependencies for storage** — in-memory store with `sync.RWMutex` for thread safety. Swap for PostgreSQL by implementing the same methods against `database/sql`.
- **JWT Auth** — stateless, signed with HMAC-SHA256. Tokens expire in 24 hours.
- **Middleware chain** — clean separation of auth, admin, and logging concerns using `gorilla/mux` subrouters.
- **Atomic cart-to-order conversion** — stock is decremented and cart is cleared atomically when an order is placed.

---

## 🔄 Replacing the In-Memory Store with PostgreSQL

1. Create tables matching the models (users, products, cart_items, orders, order_items, reviews)
2. Add `github.com/lib/pq` or `github.com/jackc/pgx/v5` to go.mod
3. Implement the same methods (`CreateUser`, `FindUserByEmail`, etc.) against `*sql.DB`
4. Replace `database.Init()` in `main.go` with a DB connection call

---

## 📦 Dependencies

| Package | Purpose |
|---------|---------|
| `gorilla/mux` | HTTP router with path variables |
| `golang-jwt/jwt` | JWT token generation & parsing |
| `rs/cors` | CORS headers for frontend |
| `golang.org/x/crypto` | bcrypt password hashing |
| `google/uuid` | UUID generation |

---

## 🔮 Extending the Project

- **Add PostgreSQL** — swap the in-memory store for a real DB
- **Add Redis** — session management, rate limiting, cart caching
- **Add Stripe payments** — integrate `/orders/{id}/pay` endpoint
- **Add image uploads** — product images via S3/Cloudinary
- **Add admin dashboard** — React frontend with order management
- **Add email notifications** — order confirmation via SMTP/SendGrid
- **Deploy** — Dockerize with a `Dockerfile` + `docker-compose.yml`