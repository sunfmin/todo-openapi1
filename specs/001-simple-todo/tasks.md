# Tasks: Simple Todo System

**Input**: Design documents from `/specs/001-simple-todo/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/

**Testing**: TDD mandatory - write tests BEFORE implementation.
**Organization**: Tasks grouped by user story for independent implementation.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3, US4)
- Include exact file paths in descriptions

## Go Project Structure

- **OpenAPI**: `api/openapi/` (API contract definitions - YAML)
- **Generated Code**: `api/gen/todo/` (generated Go types and server interfaces via oapi-codegen)
- **Services**: `services/` (PUBLIC - business logic, returns generated types)
- **Handlers**: `handlers/` (PUBLIC - HTTP layer with `*_test.go`)
- **Models**: `internal/models/` (GORM - internal only)
- **Fixtures**: `testutil/` (helpers and fixtures)

---

## Phase 1: Setup

- [ ] T001 Initialize Go module with `go mod init todo-api` (Go 1.22+)
- [ ] T002 [P] Create directory structure: `api/openapi/`, `api/gen/todo/`, `services/`, `handlers/`, `internal/models/`, `internal/config/`, `testutil/`, `cmd/api/`
- [ ] T003 [P] Copy OpenAPI spec from `specs/001-simple-todo/contracts/todo-api.yaml` to `api/openapi/todo.yaml`
- [ ] T004 [P] Create oapi-codegen config in `api/gen/todo/oapi-codegen.yaml`
- [ ] T005 Install oapi-codegen and generate code in `api/gen/todo/api.gen.go`

---

## Phase 2: Foundation (⚠️ BLOCKS all user stories)

- [ ] T010 Setup testcontainers-go in `testutil/db.go` (`SetupTestDB()`, `TruncateTables()`)
- [ ] T011 [P] Create sentinel errors in `services/errors.go` (`ErrTodoNotFound`, `ErrInvalidTitle`, `ErrTitleTooLong`)
- [ ] T012 [P] Create HTTP error codes in `handlers/error_codes.go` with `ServiceErr` mapping
- [ ] T013 [P] Create helpers in `handlers/helpers.go` (`RespondWithJSON()`, `RespondWithError()`, `HandleServiceError()`)
- [ ] T014 [P] Create GORM model in `internal/models/todo.go`
- [ ] T015 [P] Create config loader in `internal/config/config.go`
- [ ] T016 Create `services/migrations.go` with `AutoMigrate()` function
- [ ] T017 [P] Setup routing builder in `handlers/routes.go`
- [ ] T018 [P] Setup middleware in `handlers/middleware.go` (tracing, logging)

---

## Phase 3: User Story 1 - Create a Todo Item (P1) 🎯 MVP

**Goal**: Allow users to create new todo items with a title
**Acceptance Scenarios**: US1-AS1, US1-AS2

### Step 1: Tests (Red) 🔴

- [ ] T030 [P] [US1] Create test fixtures in `testutil/fixtures.go` (`CreateTestTodo()`)
- [ ] T031 [US1] Write tests for US1-AS1, US1-AS2 in `handlers/todo_handler_test.go` (POST /api/todos)
- [ ] T032 [US1] Add edge case tests: empty title, whitespace title, title > 500 chars, malformed JSON
- [ ] T033 [US1] **RUN TESTS** - Verify FAIL (red) ❌

### Step 2: Implementation (Green) 🟢

- [ ] T034 [US1] Define `TodoService` interface in `services/todo_service.go`
- [ ] T035 [US1] Implement `Create()` method in `services/todo_service.go` (validation, GORM insert)
- [ ] T036 [US1] Implement `StrictServerInterface.CreateTodo()` in `handlers/todo_handler.go`
- [ ] T037 [US1] Register routes in `handlers/routes.go`
- [ ] T038 [US1] **RUN TESTS** - Verify PASS (green) ✅

### Step 3: Verify ✅

- [ ] T039 [US1] Run `go test -race ./...` - verify no race conditions
- [ ] T040 [US1] Verify test names include scenario IDs (US1-AS1, US1-AS2)

---

## Phase 4: User Story 2 - View All Todos (P1)

**Goal**: Allow users to view all their todo items
**Acceptance Scenarios**: US2-AS1, US2-AS2

### TDD Cycle

- [ ] T050 [US2] Write tests for US2-AS1 (empty list), US2-AS2 (list with items) in `handlers/todo_handler_test.go` (GET /api/todos)
- [ ] T051 [US2] **RUN TESTS** - Verify FAIL ❌
- [ ] T052 [US2] Implement `List()` method in `services/todo_service.go`
- [ ] T053 [US2] Implement `StrictServerInterface.ListTodos()` in `handlers/todo_handler.go`
- [ ] T054 [US2] **RUN TESTS** - Verify PASS ✅

---

## Phase 5: User Story 3 - Mark Todo as Complete (P2)

**Goal**: Allow users to update todo completion status
**Acceptance Scenarios**: US3-AS1, US3-AS2

### TDD Cycle

- [ ] T060 [US3] Write tests for US3-AS1 (mark complete), US3-AS2 (reopen) in `handlers/todo_handler_test.go` (PUT /api/todos/{id})
- [ ] T061 [US3] Add edge case tests: non-existent ID (404), invalid UUID format (400), update title validation
- [ ] T062 [US3] **RUN TESTS** - Verify FAIL ❌
- [ ] T063 [US3] Implement `GetByID()` and `Update()` methods in `services/todo_service.go`
- [ ] T064 [US3] Implement `StrictServerInterface.GetTodo()` and `UpdateTodo()` in `handlers/todo_handler.go`
- [ ] T065 [US3] **RUN TESTS** - Verify PASS ✅

---

## Phase 6: User Story 4 - Delete a Todo (P3)

**Goal**: Allow users to delete todo items
**Acceptance Scenarios**: US4-AS1, US4-AS2

### TDD Cycle

- [ ] T070 [US4] Write tests for US4-AS1 (delete existing), US4-AS2 (delete one of many) in `handlers/todo_handler_test.go` (DELETE /api/todos/{id})
- [ ] T071 [US4] Add edge case tests: non-existent ID (404), invalid UUID format (400)
- [ ] T072 [US4] **RUN TESTS** - Verify FAIL ❌
- [ ] T073 [US4] Implement `Delete()` method in `services/todo_service.go`
- [ ] T074 [US4] Implement `StrictServerInterface.DeleteTodo()` in `handlers/todo_handler.go`
- [ ] T075 [US4] **RUN TESTS** - Verify PASS ✅

---

## Phase 7: Main Entry Point

- [ ] T080 Create `cmd/api/main.go` with database connection, service initialization, and server startup
- [ ] T081 Add graceful shutdown handling
- [ ] T082 Verify server starts and responds to requests

---

## Phase 8: Polish

- [ ] T090 [P] Run `go test -cover ./...` - verify >80% coverage
- [ ] T091 [P] Run `go test -race ./...` - verify no race conditions
- [ ] T092 [P] Run `go vet ./...` - verify no issues
- [ ] T093 Verify ALL acceptance scenarios have tests (US1-AS1, US1-AS2, US2-AS1, US2-AS2, US3-AS1, US3-AS2, US4-AS1, US4-AS2)
- [ ] T094 Verify ALL edge cases have tests (validation, 404s, malformed input)
- [ ] T095 Create README.md with setup and usage instructions

---

## Execution Order

**Phase Dependencies**:
- Phase 1 (Setup) → Phase 2 (Foundation) → Phase 3-6 (User Stories) → Phase 7 (Main) → Phase 8 (Polish)
- Foundation BLOCKS all user stories
- User stories 1 & 2 (P1) should be done first
- User stories 3 & 4 can proceed after US1 & US2

**TDD Cycle** (Constitution Principle VI):
- Tests (red) → Implementation (green) → Verify
- Tests BEFORE implementation (mandatory)
- Run tests after EVERY code change
- Story complete ONLY when all tests pass

**Parallel**: Tasks marked [P] can run in parallel

## Implementation Strategy

**MVP First** (Stories 1 & 2): Setup → Foundation → US1 (Create) → US2 (List) → Validate

**Incremental**: Each story follows TDD cycle, checkpoint after each

## Task Summary

| Phase | Tasks | Description |
|-------|-------|-------------|
| Setup | T001-T005 | Project initialization |
| Foundation | T010-T018 | Core infrastructure |
| US1 (Create) | T030-T040 | Create todo - MVP |
| US2 (List) | T050-T054 | List todos - MVP |
| US3 (Update) | T060-T065 | Update todo |
| US4 (Delete) | T070-T075 | Delete todo |
| Main | T080-T082 | Entry point |
| Polish | T090-T095 | Quality assurance |

**Total Tasks**: 42
**MVP Tasks** (US1 + US2): 24 tasks
