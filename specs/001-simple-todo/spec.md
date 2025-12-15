# Feature Specification: Simple Todo System

**Feature Branch**: `001-simple-todo`  
**Created**: 2024-12-15  
**Status**: Draft  
**Input**: User description: "create a very simple todo system with OpenAPI"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Create a Todo Item (Priority: P1)

As a user, I want to create a new todo item so that I can track tasks I need to complete.

**Why this priority**: Creating todos is the fundamental action of any todo system. Without the ability to add items, the system has no value.

**Independent Test**: Can be fully tested by creating a todo item via API and verifying it returns the created item with an ID. Delivers immediate value as users can start tracking tasks.

**Acceptance Scenarios**:

1. **US1-AS1**: **Given** an empty todo list, **When** I create a todo with title "Buy groceries", **Then** the system returns the created todo with a unique ID, the provided title, and completed status set to false
2. **US1-AS2**: **Given** an existing todo list with items, **When** I create a new todo with title "Call mom", **Then** the new todo is added to the list without affecting existing items

---

### User Story 2 - View All Todos (Priority: P1)

As a user, I want to view all my todo items so that I can see what tasks I have.

**Why this priority**: Viewing todos is essential alongside creating them - users need to see their task list to use the system effectively.

**Independent Test**: Can be fully tested by retrieving the todo list via API and verifying the response contains all previously created items.

**Acceptance Scenarios**:

1. **US2-AS1**: **Given** no todos exist, **When** I request all todos, **Then** the system returns an empty list
2. **US2-AS2**: **Given** three todos exist, **When** I request all todos, **Then** the system returns all three todos with their IDs, titles, and completion status

---

### User Story 3 - Mark Todo as Complete (Priority: P2)

As a user, I want to mark a todo item as complete so that I can track my progress.

**Why this priority**: Completing todos is the core workflow after creating and viewing them. It enables users to track progress on their tasks.

**Independent Test**: Can be fully tested by updating a todo's completed status and verifying the change persists.

**Acceptance Scenarios**:

1. **US3-AS1**: **Given** a todo exists with completed=false, **When** I update it to completed=true, **Then** the system returns the updated todo with completed=true
2. **US3-AS2**: **Given** a todo exists with completed=true, **When** I update it to completed=false, **Then** the system returns the updated todo with completed=false (allowing users to reopen tasks)

---

### User Story 4 - Delete a Todo (Priority: P3)

As a user, I want to delete a todo item so that I can remove tasks I no longer need.

**Why this priority**: Deletion is important for list hygiene but is less critical than creating, viewing, and completing todos.

**Independent Test**: Can be fully tested by deleting a todo and verifying it no longer appears in the list.

**Acceptance Scenarios**:

1. **US4-AS1**: **Given** a todo exists, **When** I delete it, **Then** the system confirms deletion and the todo no longer appears in the list
2. **US4-AS2**: **Given** multiple todos exist, **When** I delete one todo, **Then** only that specific todo is removed and others remain unchanged

---

### Edge Cases

**Invalid or Missing Input**:
- Creating a todo with empty or whitespace-only title returns a validation error
- Creating a todo with a title exceeding 500 characters returns a validation error
- Sending malformed request body returns a parsing error

**Boundary Conditions**:
- System handles todo titles at exactly 1 character and 500 characters
- System handles retrieving an empty todo list gracefully

**Data Conflicts**:
- Updating a todo that does not exist returns a 404 Not Found error
- Deleting a todo that does not exist returns a 404 Not Found error
- Retrieving a specific todo that does not exist returns a 404 Not Found error

**System Errors**:
- System returns appropriate error when database is unavailable
- System handles concurrent modifications gracefully

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST allow users to create a todo item with a title (required) and optional completed status
- **FR-002**: System MUST generate a unique identifier for each todo item upon creation
- **FR-003**: System MUST default the completed status to false when not provided during creation
- **FR-004**: System MUST allow users to retrieve all todo items
- **FR-005**: System MUST allow users to retrieve a single todo item by its ID
- **FR-006**: System MUST allow users to update a todo item's title and/or completed status
- **FR-007**: System MUST allow users to delete a todo item by its ID
- **FR-008**: System MUST persist todo items so they survive server restarts
- **FR-009**: System MUST validate that todo titles are non-empty and do not exceed 500 characters
- **FR-010**: System MUST expose the API following OpenAPI 3.0 specification

**Error Handling Requirements** (Constitution Principle XIII):
- **FR-ERR-001**: System MUST provide clear error messages when operations fail
- **FR-ERR-002**: System MUST distinguish between user errors (invalid input) and system errors (technical failures)
- **FR-ERR-003**: Error messages MUST NOT expose sensitive technical details to users
- **FR-ERR-004**: System MUST return 404 Not Found when operating on non-existent todo items
- **FR-ERR-005**: System MUST return 400 Bad Request for validation failures with descriptive messages

### Key Entities

- **Todo**: Represents a task to be completed. Contains a unique identifier, title (text description of the task), and completed status (boolean indicating whether the task is done). Created timestamp may be included for ordering purposes.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Users can create a new todo item in under 500ms response time
- **SC-002**: Users can retrieve all todos (up to 1000 items) in under 1 second response time
- **SC-003**: 100% of acceptance scenarios pass automated testing
- **SC-004**: API conforms to OpenAPI 3.0 specification and can be validated by standard OpenAPI tools

### Verification Requirements

All acceptance scenarios and edge cases listed above MUST be:

- **Testable**: Each scenario can be demonstrated and verified in a test environment
- **Complete**: Tests verify the entire expected behavior, not partial outcomes
- **Automated**: Tests can be run repeatedly without manual intervention
- **Independent**: Each scenario can be tested separately

Every acceptance scenario (US#-AS#) listed above will have a corresponding automated test that validates the expected outcome matches the "Then" clause (Constitution Principle VIII).

### Testing Requirements

Implementation MUST follow Constitution Testing Principles:

- **I. Integration Testing (No Mocking)**: Real PostgreSQL via testcontainers (NO mocking in implementation code), test isolation with table truncation, fixtures via GORM. Mocking ONLY in test code (`*_test.go`) for external systems with written justification. Mock implementations NEVER in production code files.
- **II. Table-Driven Design**: Test cases as slices of structs with descriptive `name` fields, execute using `t.Run(testCase.name, func(t *testing.T) {...})`
- **III. Comprehensive Edge Case Coverage**: All edge cases listed above MUST have corresponding tests (input validation, boundary conditions, auth, data state, database, HTTP)
- **IV. ServeHTTP Endpoint Testing**: Tests call root mux ServeHTTP (NOT individual handlers) using `httptest.ResponseRecorder`, identical routing configuration from shared routes package, HTTP path patterns, `r.PathValue()` for parameters
- **V. API Data Structures (Schema-First Design)**: Choose ONE approach: (A) OpenAPI with oapi-codegen - generate Go types and `StrictServerInterface`, (B) Protobuf - generate Go types via `protoc`, use `protocmp.Transform()` for tests, (C) Hybrid - OpenAPI → Protobuf via `openapi2proto`. Tests MUST use generated structs (NO `map[string]interface{}`), compare using `cmp.Diff()` (NO `==`, `reflect.DeepEqual`, or individual field checks). Expected values MUST be derived from TEST FIXTURES (request data, database fixtures, config). Copy from response ONLY for truly random fields: UUIDs, timestamps, crypto-rand tokens.
- **VI. Continuous Test Verification**: Tests MUST be executed after EVERY code change. Run `go test -v ./...` and `go test -v -race ./...` for concurrency safety. Tests MUST pass before commit. Test failures MUST be fixed immediately (NO skipping/disabling tests).
- **VII. Root Cause Tracing (Debugging Discipline)**: When problems occur, MUST trace backward through call chain to find root cause. Distinguish symptoms from root causes. Fixes MUST address source, NOT work around symptoms. Test cases MUST NOT be removed or weakened. Use debuggers and logging to understand control flow.
- **VIII. Acceptance Scenario Coverage (Spec-to-Test Mapping)**: Every user scenario (US#-AS#) in this spec MUST have corresponding automated test. Test case names MUST reference source scenarios (e.g., "US1-AS1: New customer enrolls"). Tests MUST validate complete "Then" clause, not partial behavior.
- **IX. Test Coverage & Gap Analysis**: Run `go test -coverprofile=coverage.out ./...` and `go tool cover -func=coverage.out` to identify gaps. Target >80% coverage for business logic. Remove dead code if unreachable.

### Architecture Requirements

Implementation MUST follow Constitution System Architecture Principles:

- **X. Service Layer Architecture (Dependency Injection)**: Business logic MUST be Go interfaces (service layer). Services MUST NOT depend on HTTP types (only `context.Context` allowed). Handlers MUST be thin wrappers delegating to services. Services and handlers MUST be in public packages (NOT `internal/`) for reusability. External dependencies MUST be injected via builder pattern: `NewService(db).WithLogger(log).Build()`. Service methods MUST use protobuf structs for ALL parameters and return types (NO primitives, NO maps). `cmd/main.go` MUST ONLY call handlers or services (NEVER `internal/` packages directly).

- **XI. Distributed Tracing (OpenTracing)**: HTTP endpoints MUST create OpenTracing spans with operation name (e.g., "POST /api/products"). Service methods SHOULD create child spans (e.g., "ProductService.Create"). Database operations: ONE span per transaction (NOT per SQL query - too much overhead). External calls (HTTP, gRPC) MUST propagate trace context. Errors MUST set `span.SetTag("error", true)`. Spans MUST include tags: `http.method`, `http.url`, `http.status_code`. Development/Tests use `opentracing.NoopTracer{}`, Production configured from environment variables.

- **XII. Context-Aware Operations**: Service methods MUST accept `context.Context` as first parameter. HTTP handlers MUST use `r.Context()`. Database operations MUST use `db.WithContext(ctx)`. External HTTP calls MUST use `http.NewRequestWithContext(ctx, ...)`. Long-running operations MUST check context cancellation periodically. Tests MUST verify context cancellation behavior. **Rationale**: Enables timeout handling, graceful cancellation, trace propagation, prevents resource leaks.

- **XIII. Comprehensive Error Handling**: Two-layer strategy with environment-aware details. **Service Layer**: Sentinel errors (package-level vars) with `fmt.Errorf("%w")` wrapping for error breadcrumb trail. **HTTP Layer**: Singleton error code struct with automatic service error mapping via `HandleServiceError()` (NO switch statements). **Environment-Aware Details**: ErrorResponse includes `details` field with full error chain by default; hidden when `HIDE_ERROR_DETAILS=true`. `RespondWithError(w, errCode, err)` always passes original error. **Testing**: ALL errors (sentinel + HTTP codes) MUST have test cases. Error assertions MUST use error code definitions (NOT literal strings).
