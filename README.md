# go-review-sample

A sample layered Go REST API, built to exercise an AI code-review agent
against realistic, non-trivial code (not a toy "hello world"). It manages
users, products, and orders, with order placement enforcing stock via a
row-locked database transaction.

## Stack

- **Web framework:** [Echo v4](https://echo.labstack.com/)
- **Database:** PostgreSQL via [pgx v5](https://github.com/jackc/pgx) (pgxpool)
- **Validation:** go-playground/validator
- **Password hashing:** bcrypt (golang.org/x/crypto)

## Architecture

```
cmd/api/main.go        -- composition root: config, DB pool, wiring, HTTP server
internal/config        -- env-based configuration
internal/database      -- pgx pool setup
internal/model         -- domain structs (User, Product, Order, OrderItem)
internal/dto           -- request/response shapes + validation tags
internal/repository    -- SQL queries, one file per aggregate; interfaces for testability
internal/service       -- business logic: hashing, stock checks, order orchestration
internal/handler       -- Echo handlers: binding, validation, status codes
internal/middleware    -- request ID + centralized error handling
migrations             -- plain SQL schema (up/down)
```

Each layer only talks to the layer directly below it:
`handler -> service -> repository -> database`.

## Notable design points worth reviewing

- **Order placement is transactional.** `OrderService.PlaceOrder` locks each
  product row (`SELECT ... FOR UPDATE`) and decrements stock inside a single
  DB transaction via `OrderRepository.WithTx`, so concurrent orders can't
  oversell stock. If any item fails, the whole order rolls back.
- **Repository interfaces** exist so services can be unit tested against
  fakes/mocks without a real database.
- **Errors are translated at each boundary**: pgx/Postgres errors ->
  `repository` sentinel errors -> `service` sentinel errors -> HTTP status
  codes in the handler. Nothing lower-level leaks into HTTP responses.
- **Historical price capture**: `order_items.price_cents` is copied from the
  product at order time, so later price changes don't rewrite history.
- **Generic auth errors**: `Authenticate` returns the same error for
  "unknown email" and "wrong password" to avoid user enumeration.

## Running locally

1. Start Postgres and create a database.
2. Apply `migrations/001_init.up.sql`.
3. Copy `.env.example` to `.env` and adjust credentials.
4. `go mod tidy` (requires network access to the Go module proxy).
5. `go run ./cmd/api`

## API

| Method | Path                     | Description                    |
|--------|--------------------------|---------------------------------|
| GET    | /health                  | Liveness check                  |
| POST   | /api/v1/users            | Register a user                 |
| GET    | /api/v1/users            | List users                      |
| GET    | /api/v1/users/:id        | Get a user                      |
| PUT    | /api/v1/users/:id        | Update a user's name             |
| DELETE | /api/v1/users/:id        | Delete a user                   |
| GET    | /api/v1/users/:id/orders | List a user's orders            |
| POST   | /api/v1/products         | Create a product                |
| GET    | /api/v1/products         | List products                   |
| GET    | /api/v1/products/:id     | Get a product                   |
| PUT    | /api/v1/products/:id     | Update a product                |
| DELETE | /api/v1/products/:id     | Delete a product                |
| POST   | /api/v1/orders           | Place an order (transactional)  |
| GET    | /api/v1/orders/:id       | Get an order with its items     |

## Note for reviewers

This project was generated as fixture data to test an AI code-review agent
and has **not** been run against a live database or `go vet`/`go build` in
this environment (the sandbox that generated it has no access to the Go
module proxy). Do a `go build ./...` locally after `go mod tidy` before
relying on it as "known-good" baseline code.
