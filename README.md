# Payment Order API

An online-store backend built with Go, Gin, PostgreSQL, Redis, JWT, Swagger, and a 5-goroutine worker pool for asynchronous payment processing.

## Features

- JWT authentication with `POST /register` and `POST /login`
- Product CRUD APIs
- Order creation with stock validation and total calculation
- PostgreSQL persistence
- Redis payment queue
- Background payment workers
- Simulated payment processing with random `SUCCESS` or `FAILED`
- Order status updates to `PAID` or `PAYMENT_FAILED`
- Swagger UI at `GET /swagger`
- Docker Compose for API, PostgreSQL, and Redis
- Unit tests for auth, order logic, payment logic, and queue decoding

## Run

```bash
docker compose up --build
```

Open Swagger:

```text
http://localhost:8080/swagger
```

## Local Run Without Docker

Start PostgreSQL and Redis, create a database named `payment_order`, then:

```bash
go mod download
go run ./cmd/server
```

## Main Flow

1. Register or login and copy the JWT.
2. Create a product.
3. Create an order with `POST /orders`.
4. The API saves the order as `PENDING`, creates a payment as `QUEUED`, pushes a payment job to Redis, and responds immediately.
5. One of 5 workers pulls the job, waits 2 seconds, marks payment `SUCCESS` or `FAILED`, and updates the order.
6. Check status with `GET /orders/:id` and `GET /payments/:id`.

## Example

Register:

```bash
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Admin","email":"admin@example.com","password":"secret123"}'
```

Create product:

```bash
curl -X POST http://localhost:8080/products \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"name":"iPhone 16","price":80000,"stock":50}'
```

Create order:

```bash
curl -X POST http://localhost:8080/orders \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"product_id":1,"quantity":2}'
```

## Folder Structure

```text
payment-order-api/
├── cmd/server/
├── internal/
│   ├── auth/
│   ├── config/
│   ├── database/
│   ├── handler/
│   ├── middleware/
│   ├── model/
│   ├── order/
│   ├── payment/
│   ├── product/
│   ├── repository/
│   ├── service/
│   └── worker/
├── migrations/
├── configs/
├── docs/
├── docker/
├── scripts/
├── Dockerfile
├── docker-compose.yml
├── go.mod
└── README.md
```
