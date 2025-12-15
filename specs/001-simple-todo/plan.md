# Implementation Plan: Simple Todo System

**Branch**: `001-simple-todo` | **Date**: 2024-12-15 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/001-simple-todo/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/commands/plan.md` for the execution workflow.

## Summary

A simple REST API for managing todo items with CRUD operations. Uses OpenAPI 3.0 specification with oapi-codegen for type-safe Go code generation. Persists data to PostgreSQL via GORM.

## Technical Context

**Stack**: Go 1.22+, PostgreSQL 15+, GORM, oapi-codegen, OpenTracing, testcontainers-go  
**Project Type**: Single Go API  
**Target**: Linux server (containerized)  
**Performance**: <500ms response time for all operations  
**Scale**: Simple single-user system, up to 1000 todos

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### Testing Principles (I-IX)
- [x] **I. Integration Testing (No Mocking)**: Real PostgreSQL via testcontainers, test isolation with table truncation, fixtures via GORM, NO mocks in implementation code, mocking ONLY in `*_test.go` for external systems with justification. Test setup uses public APIs and dependency injection (NOT direct `internal/` package imports). Exception: `testutil/` MAY import `internal/models` strictly for fixtures.
- [x] **II. Table-Driven Design**: Test cases as slices of structs with descriptive `name` fields, execute using `t.Run(testCase.name, func(t *testing.T) {...})`
- [x] **III. Comprehensive Edge Case Coverage**: Input validation (empty/nil, invalid formats, SQL injection, XSS), boundaries (zero/negative/max), auth (missing/expired/invalid tokens), data state (404s, conflicts), database (constraint violations, foreign key failures), HTTP (wrong methods, missing headers, invalid content-types, malformed JSON)
- [x] **IV. ServeHTTP Endpoint Testing**: Call root mux ServeHTTP (NOT individual handlers) using `httptest.ResponseRecorder`, identical routing configuration, HTTP path patterns, `r.PathValue()` for parameters
- [x] **V. API Data Structures (Schema-First Design)**: **Using Option A (OpenAPI/oapi-codegen)**
  - API contracts in OpenAPI specs (`api/openapi/todo.yaml`)
  - Go code generated via `oapi-codegen`
  - Implement `StrictServerInterface`
  - Tests use generated structs, compare using `cmp.Diff()`
- [x] **VI. Continuous Test Verification**: Run `go test -v ./...` after every change, pass before commit, fix failures immediately, run with `-race` for concurrency safety
- [x] **VII. Root Cause Tracing**: Trace backward through call chain, distinguish symptoms from root causes, fix source NOT symptoms, NEVER remove/weaken tests, use debuggers/logging
- [x] **VIII. Acceptance Scenario Coverage**: Every user scenario (US#-AS#) in spec.md has corresponding test, test case names reference scenarios, validate complete "Then" clause
- [x] **IX. Test Coverage & Gap Analysis**: Run `go test -coverprofile=coverage.out ./...`, analyze with `go tool cover -func=coverage.out`, target >80%, remove dead code if unreachable

### System Architecture (X)
- [x] **X. Service Layer Architecture**: Business logic in Go interfaces (service layer), services MUST NOT depend on HTTP types (only `context.Context` allowed), handlers thin wrappers
- [x] **ALL Validation in Services**: Handlers MUST NOT validate input (including empty/nil checks). Handlers ONLY: decode request, extract path params, call service, write response
- [x] **Package Structure**: Services/handlers in public packages (NOT `internal/`) for reusability, external dependencies injected via builder pattern
- [x] **Builder Pattern**: Services use `NewService(db).WithLogger(log).Build()` (required params in constructor, optional via `With*()` methods). Routes use builder: `NewRouter(svc, db).WithMiddlewares(...).Build()`
- [x] **Service Method Parameters**: Use oapi-codegen generated structs for ALL parameters and return types
- [x] **Main Entry Point**: `cmd/main.go` MUST ONLY call handlers or services (NEVER `internal/` packages directly). If needs `internal/` functionality, promote to public service
- [x] **Data Flow**: HTTP → Handler (thin) → Service (oapi-codegen types) → GORM Model → Database

### Distributed Tracing (XI)
- [x] **XI. Distributed Tracing (OpenTracing)**: HTTP endpoints MUST create OpenTracing spans with operation name (e.g., "POST /api/todos")
- [x] **Service Spans**: Service methods SHOULD create child spans (e.g., "TodoService.Create")
- [x] **Database Operations**: ONE span per transaction (NOT per SQL query - too much overhead)
- [x] **External Calls**: HTTP/gRPC MUST propagate trace context
- [x] **Error Tagging**: Errors MUST set `span.SetTag("error", true)`
- [x] **Span Tags**: MUST include `http.method`, `http.url`, `http.status_code`
- [x] **Setup**: Development/Tests use `opentracing.NoopTracer{}`, Production configured from env vars (Jaeger, Zipkin, Datadog)

### Context-Aware Operations (XII)
- [x] **XII. Context-Aware Operations**: Service methods MUST accept `context.Context` as first parameter
- [x] **HTTP Handlers**: MUST use `r.Context()`
- [x] **Database Operations**: MUST use `db.WithContext(ctx)`
- [x] **External HTTP Calls**: MUST use `http.NewRequestWithContext(ctx, ...)`
- [x] **Long-Running Operations**: MUST check context cancellation periodically (`select { case <-ctx.Done(): return ctx.Err() }`)
- [x] **Tests**: MUST verify context cancellation behavior

### Error Handling Strategy (XIII)
- [x] **XIII. Comprehensive Error Handling**: Two-layer strategy (service + HTTP) with environment-aware details
- [x] **Service Layer**: Sentinel errors (package-level vars in `services/errors.go`) with `fmt.Errorf("%w")` wrapping for breadcrumb trail
- [x] **HTTP Layer**: Singleton error code struct in `handlers/error_codes.go` with `ServiceErr` field for automatic mapping via `HandleServiceError()`
- [x] **Environment-Aware Details**: ErrorResponse includes `details` field with full error chain by default; hidden when `HIDE_ERROR_DETAILS=true`
- [x] **RespondWithError Signature**: `RespondWithError(w, errCode, err)` - always pass original error for details
- [x] **Startup Config**: Call `handlers.SetHideErrorDetails(true)` in `main.go` when env var set
- [x] **Testing**: ALL errors (sentinel + HTTP codes) MUST have test cases
- [x] **Error Assertions**: Tests use error code definitions (NOT literal strings)
- [x] **Context Errors**: `HandleServiceError()` checks `context.Canceled` and `context.DeadlineExceeded` first

## Project Structure

### Documentation (this feature)

```text
specs/001-simple-todo/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)

```text
api/
├── openapi/               # OpenAPI specifications (SINGLE SOURCE OF TRUTH)
│   └── todo.yaml          # Todo API contract definition
└── gen/                   # oapi-codegen generated code (PUBLIC - must be importable)
    └── todo/
        ├── oapi-codegen.yaml  # oapi-codegen configuration
        └── api.gen.go         # Generated types and server interface

services/                   # PUBLIC package - business logic (reusable by external apps)
├── todo_service.go        # TodoService interface and implementation
├── errors.go              # Sentinel errors (ErrTodoNotFound, ErrInvalidTitle, etc.)
└── migrations.go          # AutoMigrate() function for external apps

handlers/                   # PUBLIC package - HTTP handlers (reusable)
├── todo_handler.go        # StrictServerInterface implementation
├── todo_handler_test.go   # Integration tests
├── error_codes.go         # HTTP error code singleton with ServiceErr mapping
├── helpers.go             # RespondWithJSON(), RespondWithError()
├── middleware.go          # App-specific middleware (tracing, logging)
└── routes.go              # Shared routing configuration (builder pattern)

internal/                   # INTERNAL - implementation details only
├── models/                # GORM models (internal - services return oapi-codegen types)
│   └── todo.go
└── config/                # Configuration loading
    └── config.go

cmd/
└── api/                   # Main application entry point
    └── main.go

testutil/                   # Test helpers and fixtures
├── fixtures.go            # CreateTestTodo() functions with default values
└── db.go                  # setupTestDB() with testcontainers
```

**Structure Decision**: Single Go API using OpenAPI with oapi-codegen (Option A). No Protobuf needed for this simple REST-only API.

**Architecture** (Constitution Principle X):
- Services/handlers: PUBLIC packages (return oapi-codegen types, reusable)
- Models: `internal/models/` (GORM only, never exposed)
- Generated types: PUBLIC `api/gen/todo/` (external apps need these)
- `AutoMigrate()`: Exported in `services/migrations.go`

## Testing Strategy

### Test-First Development (TDD)

TDD workflow (Constitution Development Workflow):

1. **Design**: Define API contract (OpenAPI or Protobuf) → generate Go code
2. **Red**: Write integration tests → verify FAIL
3. **Green**: Implement → run tests → verify PASS
4. **Refactor**: Improve code → run tests after each change
5. **Complete**: Done only when ALL tests pass

### TDD Cycle (Same Pattern)

- [ ] T080 [US2] Define API contract (OpenAPI or Protobuf) → Generate Go code
- [ ] T081 [US2] Write tests (US2-AS1, US2-AS2 + edge cases) → Verify FAIL 
- [ ] T082 [US2] Implement (model, errors, service, handler, routes) → RUN TESTS → Verify PASS 
- [ ] T083 [US2] Refactor → Run tests after each change 
- [ ] T084 [US2] Coverage analysis → Verify >80%

### API Contract Workflow

**Using Option A: OpenAPI with oapi-codegen**:
- Define API contract in `api/openapi/todo.yaml`
- Generate Go code: `go generate ./api/gen/todo/...`
- Implement the generated `StrictServerInterface`
- Use generated types in handlers and tests

### Integration Testing Requirements

Constitution Testing Principles I-IX:

- **Integration tests ONLY** (NO mocking in implementation code), real PostgreSQL via testcontainers
- **Mocking Policy**: ONLY in test code (`*_test.go`) for external systems with justification, NEVER in production code
- **Test Setup**: Use public APIs and dependency injection (NOT direct `internal/` package imports). Exception: `testutil/` MAY import `internal/models` strictly for fixtures.
- **Table-driven** with `name` fields, execute using `t.Run(testCase.name, func(t *testing.T) {...})`
- **Edge cases MANDATORY**: Input validation (empty/nil, invalid formats, SQL injection, XSS), boundaries (zero/negative/max), auth (missing/expired/invalid tokens), data state (404s, conflicts), database (constraint violations, foreign key failures), HTTP (wrong methods, missing headers, invalid content-types, malformed JSON)
- **ServeHTTP testing** via root mux (NOT individual handlers), identical routing configuration from shared routes package
- **Protobuf** structs (NO `map[string]interface{}`), use `cmp.Diff()` with `protocmp.Transform()`
- **Derive from fixtures** (request data, database fixtures, config). Copy from response ONLY for truly random: UUIDs, timestamps, crypto-rand tokens. Read `testutil/fixtures.go` for defaults.
- **Run tests** after EVERY change: `go test -v ./...` and `go test -v -race ./...` (Principle VI)
- **Map scenarios** to tests (US#-AS# in test case names, Principle VIII)
- **Coverage >80%** for business logic (Principle IX), analyze gaps with `go tool cover -func=coverage.out`

### Error Handling Strategy

Constitution Principle XIII:

- **Service Layer**: Sentinel errors (package-level vars in `services/errors.go`, e.g., `var ErrProductNotFound = errors.New("product not found")`), wrap with `fmt.Errorf("context: %w", err)` for breadcrumb trail
- **HTTP Layer**: Singleton error code struct in `handlers/error_codes.go` with fields `Code`, `Message`, `HTTPStatus`, `ServiceErr` for automatic mapping
- **Automatic Mapping**: `HandleServiceError()` uses `errors.Is()` to check service errors and map to HTTP responses (NO switch statements)
- **Context Errors**: Check `context.Canceled` (499) and `context.DeadlineExceeded` (504) first
- **Testing**: ALL errors (sentinel + HTTP codes) MUST have test cases
- **Error Assertions**: Tests MUST use error code definitions from `handlers/error_codes.go` (NOT literal strings)

### Test Database Isolation

- **testcontainers-go** with PostgreSQL (Docker required)
- **Truncation**: `defer truncateTables(db, "tables...")` with CASCADE
- **Truncate in reverse dependency order** (children before parents)
- **Centralize truncation logic** in helper function
- **Parallel**: `t.Parallel()` safe

### Context-Aware Operations

Constitution Principle XII:
- Service methods MUST accept `context.Context` as first parameter
- HTTP handlers MUST use `r.Context()` and pass to services
- Database operations MUST use `db.WithContext(ctx)`
- External HTTP calls MUST use `http.NewRequestWithContext(ctx, ...)`
- Long-running operations MUST check context cancellation periodically
- Tests MUST verify context cancellation behavior
- **Rationale**: Enables timeout handling, graceful cancellation, trace propagation, prevents resource leaks

### Distributed Tracing

Constitution Principle XI:
- HTTP endpoints MUST create OpenTracing spans with operation name (e.g., "POST /api/products")
- Service methods SHOULD create child spans (e.g., "ProductService.Create")
- Database operations: ONE span per transaction (NOT per SQL query - too much overhead)
- External calls (HTTP, gRPC) MUST propagate trace context
- Errors MUST set `span.SetTag("error", true)`
- Spans MUST include tags: `http.method`, `http.url`, `http.status_code`
- Development/Tests: Use `opentracing.NoopTracer{}`
- Production: Configure from environment variables (Jaeger, Zipkin, Datadog, etc.)
- **Rationale**: Provides observability for debugging latency, understanding request flows, identifying bottlenecks

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| [e.g., 4th project] | [current need] | [why 3 projects insufficient] |
| [e.g., Repository pattern] | [specific problem] | [why direct DB access insufficient] |
