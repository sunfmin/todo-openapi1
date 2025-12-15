# Quickstart: Simple Todo System

**Feature Branch**: `001-simple-todo`
**Date**: 2024-12-15

## Prerequisites

- Go 1.22+
- Docker (for PostgreSQL via testcontainers)
- oapi-codegen: `go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest`

## Setup

```bash
# Clone and checkout feature branch
git checkout 001-simple-todo

# Install dependencies
go mod tidy

# Generate API code from OpenAPI spec
go generate ./api/gen/todo/...

# Run tests
go test -v ./...

# Run with race detector
go test -v -race ./...
```

## Running the Server

```bash
# Set environment variables
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/todo?sslmode=disable"
export PORT=8080

# Run the server
go run ./cmd/api/main.go
```

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | /api/todos | List all todos |
| POST | /api/todos | Create a new todo |
| GET | /api/todos/{id} | Get a todo by ID |
| PUT | /api/todos/{id} | Update a todo |
| DELETE | /api/todos/{id} | Delete a todo |

## Example Requests

### Create a Todo

```bash
curl -X POST http://localhost:8080/api/todos \
  -H "Content-Type: application/json" \
  -d '{"title": "Buy groceries"}'
```

Response:
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Buy groceries",
  "completed": false
}
```

### List All Todos

```bash
curl http://localhost:8080/api/todos
```

Response:
```json
[
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "title": "Buy groceries",
    "completed": false
  }
]
```

### Get a Todo

```bash
curl http://localhost:8080/api/todos/550e8400-e29b-41d4-a716-446655440000
```

### Update a Todo (Mark Complete)

```bash
curl -X PUT http://localhost:8080/api/todos/550e8400-e29b-41d4-a716-446655440000 \
  -H "Content-Type: application/json" \
  -d '{"completed": true}'
```

### Delete a Todo

```bash
curl -X DELETE http://localhost:8080/api/todos/550e8400-e29b-41d4-a716-446655440000
```

## Test Scenarios

### US1: Create a Todo Item
- **US1-AS1**: Create todo with title → returns todo with ID and completed=false
- **US1-AS2**: Create todo when list has items → new todo added without affecting others

### US2: View All Todos
- **US2-AS1**: List todos when empty → returns empty array
- **US2-AS2**: List todos when items exist → returns all todos

### US3: Mark Todo as Complete
- **US3-AS1**: Update completed=false to true → returns updated todo
- **US3-AS2**: Update completed=true to false → allows reopening tasks

### US4: Delete a Todo
- **US4-AS1**: Delete existing todo → returns 204, todo removed
- **US4-AS2**: Delete one of many → only that todo removed

### Edge Cases
- Create with empty title → 400 Bad Request
- Create with title > 500 chars → 400 Bad Request
- Get/Update/Delete non-existent ID → 404 Not Found
- Invalid UUID format → 400 Bad Request
- Malformed JSON → 400 Bad Request

## Project Structure

```
api/
├── openapi/todo.yaml      # OpenAPI specification
└── gen/todo/              # Generated code
    ├── oapi-codegen.yaml  # Generator config
    └── api.gen.go         # Generated types & interface

services/
├── todo_service.go        # Business logic
├── errors.go              # Sentinel errors
└── migrations.go          # Database migrations

handlers/
├── todo_handler.go        # HTTP handlers
├── todo_handler_test.go   # Integration tests
├── error_codes.go         # Error mapping
├── helpers.go             # Response helpers
└── routes.go              # Router setup

internal/
├── models/todo.go         # GORM model
└── config/config.go       # Configuration

cmd/api/main.go            # Entry point
testutil/                  # Test helpers
```
