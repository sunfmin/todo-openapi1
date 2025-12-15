package handlers_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"

	"todo-api/api/gen/todo"
	"todo-api/handlers"
	"todo-api/services"
	"todo-api/testutil"
)

func setupTestServer(t *testing.T) (http.Handler, func()) {
	t.Helper()
	db, cleanup := testutil.SetupTestDB(t)

	// TodoServer implements StrictServerInterface directly - no separate handler needed
	server := services.NewTodoServer(db).Build()

	strictHandler := todo.NewStrictHandlerWithOptions(server, nil, todo.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  handlers.ErrorHandlerFunc,
		ResponseErrorHandlerFunc: handlers.ErrorHandlerFunc,
	})
	mux := http.NewServeMux()
	todo.HandlerFromMux(strictHandler, mux)

	return mux, func() {
		testutil.TruncateTables(db, "todos")
		cleanup()
	}
}

// TestCreateTodo tests POST /api/todos
func TestCreateTodo(t *testing.T) {
	mux, cleanup := setupTestServer(t)
	defer cleanup()

	testCases := []struct {
		name           string
		requestBody    interface{}
		expectedStatus int
		checkResponse  func(t *testing.T, body []byte)
	}{
		{
			name:           "US1-AS1: Create todo with title returns todo with ID and completed=false",
			requestBody:    todo.CreateTodoRequest{Title: "Buy groceries"},
			expectedStatus: http.StatusCreated,
			checkResponse: func(t *testing.T, body []byte) {
				var resp todo.Todo
				if err := json.Unmarshal(body, &resp); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if resp.Id == uuid.Nil {
					t.Error("Expected non-nil UUID")
				}
				expected := todo.Todo{
					Id:        resp.Id, // UUID is random
					Title:     "Buy groceries",
					Completed: false,
				}
				if diff := cmp.Diff(expected, resp); diff != "" {
					t.Errorf("Response mismatch (-want +got):\n%s", diff)
				}
			},
		},
		{
			name:           "US1-AS2: Create todo when list has items adds new todo",
			requestBody:    todo.CreateTodoRequest{Title: "Call mom"},
			expectedStatus: http.StatusCreated,
			checkResponse: func(t *testing.T, body []byte) {
				var resp todo.Todo
				if err := json.Unmarshal(body, &resp); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if resp.Title != "Call mom" {
					t.Errorf("Expected title 'Call mom', got '%s'", resp.Title)
				}
			},
		},
		{
			name:           "Edge case: Empty title returns 400",
			requestBody:    todo.CreateTodoRequest{Title: ""},
			expectedStatus: http.StatusBadRequest,
			checkResponse: func(t *testing.T, body []byte) {
				var resp todo.Error
				if err := json.Unmarshal(body, &resp); err != nil {
					t.Fatalf("Failed to unmarshal error response: %v", err)
				}
				if resp.Code != handlers.ErrCodeInvalidInput.Code {
					t.Errorf("Expected error code %s, got %s", handlers.ErrCodeInvalidInput.Code, resp.Code)
				}
			},
		},
		{
			name:           "Edge case: Whitespace-only title returns 400",
			requestBody:    todo.CreateTodoRequest{Title: "   "},
			expectedStatus: http.StatusBadRequest,
			checkResponse: func(t *testing.T, body []byte) {
				var resp todo.Error
				if err := json.Unmarshal(body, &resp); err != nil {
					t.Fatalf("Failed to unmarshal error response: %v", err)
				}
				if resp.Code != handlers.ErrCodeInvalidInput.Code {
					t.Errorf("Expected error code %s, got %s", handlers.ErrCodeInvalidInput.Code, resp.Code)
				}
			},
		},
		{
			name:           "Edge case: Title exceeding 500 chars returns 400",
			requestBody:    todo.CreateTodoRequest{Title: strings.Repeat("a", 501)},
			expectedStatus: http.StatusBadRequest,
			checkResponse: func(t *testing.T, body []byte) {
				var resp todo.Error
				if err := json.Unmarshal(body, &resp); err != nil {
					t.Fatalf("Failed to unmarshal error response: %v", err)
				}
				if resp.Code != handlers.ErrCodeTitleTooLong.Code {
					t.Errorf("Expected error code %s, got %s", handlers.ErrCodeTitleTooLong.Code, resp.Code)
				}
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			body, _ := json.Marshal(tc.requestBody)
			req := httptest.NewRequest(http.MethodPost, "/api/todos", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			if rec.Code != tc.expectedStatus {
				t.Errorf("Expected status %d, got %d. Body: %s", tc.expectedStatus, rec.Code, rec.Body.String())
			}
			if tc.checkResponse != nil {
				tc.checkResponse(t, rec.Body.Bytes())
			}
		})
	}
}

// TestListTodos tests GET /api/todos
func TestListTodos(t *testing.T) {
	mux, cleanup := setupTestServer(t)
	defer cleanup()

	testCases := []struct {
		name           string
		setup          func(t *testing.T, mux http.Handler)
		expectedStatus int
		checkResponse  func(t *testing.T, body []byte)
	}{
		{
			name:           "US2-AS1: List todos when empty returns empty array",
			setup:          func(t *testing.T, mux http.Handler) {},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, body []byte) {
				var resp []todo.Todo
				if err := json.Unmarshal(body, &resp); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if len(resp) != 0 {
					t.Errorf("Expected empty array, got %d items", len(resp))
				}
			},
		},
		{
			name: "US2-AS2: List todos when items exist returns all todos",
			setup: func(t *testing.T, mux http.Handler) {
				// Create 3 todos
				for _, title := range []string{"Todo 1", "Todo 2", "Todo 3"} {
					body, _ := json.Marshal(todo.CreateTodoRequest{Title: title})
					req := httptest.NewRequest(http.MethodPost, "/api/todos", bytes.NewReader(body))
					req.Header.Set("Content-Type", "application/json")
					rec := httptest.NewRecorder()
					mux.ServeHTTP(rec, req)
				}
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, body []byte) {
				var resp []todo.Todo
				if err := json.Unmarshal(body, &resp); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if len(resp) != 3 {
					t.Errorf("Expected 3 items, got %d", len(resp))
				}
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.setup(t, mux)

			req := httptest.NewRequest(http.MethodGet, "/api/todos", nil)
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			if rec.Code != tc.expectedStatus {
				t.Errorf("Expected status %d, got %d", tc.expectedStatus, rec.Code)
			}
			if tc.checkResponse != nil {
				tc.checkResponse(t, rec.Body.Bytes())
			}
		})
	}
}

// TestUpdateTodo tests PUT /api/todos/{id}
func TestUpdateTodo(t *testing.T) {
	mux, cleanup := setupTestServer(t)
	defer cleanup()

	// Helper to create a todo and return its ID
	createTodo := func(t *testing.T, title string) uuid.UUID {
		body, _ := json.Marshal(todo.CreateTodoRequest{Title: title})
		req := httptest.NewRequest(http.MethodPost, "/api/todos", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		var resp todo.Todo
		json.Unmarshal(rec.Body.Bytes(), &resp)
		return resp.Id
	}

	testCases := []struct {
		name           string
		setup          func(t *testing.T) string // returns todo ID as string
		requestBody    interface{}
		expectedStatus int
		checkResponse  func(t *testing.T, body []byte)
	}{
		{
			name: "US3-AS1: Mark todo as complete",
			setup: func(t *testing.T) string {
				return createTodo(t, "Test todo").String()
			},
			requestBody:    todo.UpdateTodoRequest{Completed: boolPtr(true)},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, body []byte) {
				var resp todo.Todo
				if err := json.Unmarshal(body, &resp); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if !resp.Completed {
					t.Error("Expected completed=true")
				}
			},
		},
		{
			name: "US3-AS2: Reopen completed todo",
			setup: func(t *testing.T) string {
				id := createTodo(t, "Test todo")
				// Mark as complete first
				body, _ := json.Marshal(todo.UpdateTodoRequest{Completed: boolPtr(true)})
				req := httptest.NewRequest(http.MethodPut, "/api/todos/"+id.String(), bytes.NewReader(body))
				req.Header.Set("Content-Type", "application/json")
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, req)
				return id.String()
			},
			requestBody:    todo.UpdateTodoRequest{Completed: boolPtr(false)},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, body []byte) {
				var resp todo.Todo
				if err := json.Unmarshal(body, &resp); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if resp.Completed {
					t.Error("Expected completed=false")
				}
			},
		},
		{
			name: "Edge case: Update non-existent todo returns 404",
			setup: func(t *testing.T) string {
				return uuid.New().String()
			},
			requestBody:    todo.UpdateTodoRequest{Completed: boolPtr(true)},
			expectedStatus: http.StatusNotFound,
			checkResponse: func(t *testing.T, body []byte) {
				var resp todo.Error
				if err := json.Unmarshal(body, &resp); err != nil {
					t.Fatalf("Failed to unmarshal error response: %v", err)
				}
				if resp.Code != handlers.ErrCodeNotFound.Code {
					t.Errorf("Expected error code %s, got %s", handlers.ErrCodeNotFound.Code, resp.Code)
				}
			},
		},
		{
			name: "Edge case: Update with empty title returns 400",
			setup: func(t *testing.T) string {
				return createTodo(t, "Test todo").String()
			},
			requestBody:    todo.UpdateTodoRequest{Title: strPtr("")},
			expectedStatus: http.StatusBadRequest,
			checkResponse: func(t *testing.T, body []byte) {
				var resp todo.Error
				if err := json.Unmarshal(body, &resp); err != nil {
					t.Fatalf("Failed to unmarshal error response: %v", err)
				}
				if resp.Code != handlers.ErrCodeInvalidInput.Code {
					t.Errorf("Expected error code %s, got %s", handlers.ErrCodeInvalidInput.Code, resp.Code)
				}
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			todoID := tc.setup(t)

			body, _ := json.Marshal(tc.requestBody)
			req := httptest.NewRequest(http.MethodPut, "/api/todos/"+todoID, bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			if rec.Code != tc.expectedStatus {
				t.Errorf("Expected status %d, got %d. Body: %s", tc.expectedStatus, rec.Code, rec.Body.String())
			}
			if tc.checkResponse != nil {
				tc.checkResponse(t, rec.Body.Bytes())
			}
		})
	}
}

// TestDeleteTodo tests DELETE /api/todos/{id}
func TestDeleteTodo(t *testing.T) {
	mux, cleanup := setupTestServer(t)
	defer cleanup()

	// Helper to create a todo and return its ID
	createTodo := func(t *testing.T, title string) uuid.UUID {
		body, _ := json.Marshal(todo.CreateTodoRequest{Title: title})
		req := httptest.NewRequest(http.MethodPost, "/api/todos", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		var resp todo.Todo
		json.Unmarshal(rec.Body.Bytes(), &resp)
		return resp.Id
	}

	// Helper to list todos
	listTodos := func(t *testing.T) []todo.Todo {
		req := httptest.NewRequest(http.MethodGet, "/api/todos", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		var resp []todo.Todo
		json.Unmarshal(rec.Body.Bytes(), &resp)
		return resp
	}

	testCases := []struct {
		name           string
		setup          func(t *testing.T) string // returns todo ID as string
		expectedStatus int
		checkAfter     func(t *testing.T)
	}{
		{
			name: "US4-AS1: Delete existing todo",
			setup: func(t *testing.T) string {
				return createTodo(t, "Test todo").String()
			},
			expectedStatus: http.StatusNoContent,
			checkAfter: func(t *testing.T) {
				todos := listTodos(t)
				if len(todos) != 0 {
					t.Errorf("Expected 0 todos after delete, got %d", len(todos))
				}
			},
		},
		{
			name: "US4-AS2: Delete one of many todos",
			setup: func(t *testing.T) string {
				createTodo(t, "Todo 1")
				id := createTodo(t, "Todo 2")
				createTodo(t, "Todo 3")
				return id.String()
			},
			expectedStatus: http.StatusNoContent,
			checkAfter: func(t *testing.T) {
				todos := listTodos(t)
				if len(todos) != 2 {
					t.Errorf("Expected 2 todos after delete, got %d", len(todos))
				}
			},
		},
		{
			name: "Edge case: Delete non-existent todo returns 404",
			setup: func(t *testing.T) string {
				return uuid.New().String()
			},
			expectedStatus: http.StatusNotFound,
			checkAfter:     func(t *testing.T) {},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			todoID := tc.setup(t)

			req := httptest.NewRequest(http.MethodDelete, "/api/todos/"+todoID, nil)
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			if rec.Code != tc.expectedStatus {
				body, _ := io.ReadAll(rec.Body)
				t.Errorf("Expected status %d, got %d. Body: %s", tc.expectedStatus, rec.Code, string(body))
			}
			tc.checkAfter(t)
		})
	}
}

// TestGetTodo tests GET /api/todos/{id}
func TestGetTodo(t *testing.T) {
	mux, cleanup := setupTestServer(t)
	defer cleanup()

	// Helper to create a todo and return its ID
	createTodo := func(t *testing.T, title string) uuid.UUID {
		body, _ := json.Marshal(todo.CreateTodoRequest{Title: title})
		req := httptest.NewRequest(http.MethodPost, "/api/todos", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		var resp todo.Todo
		json.Unmarshal(rec.Body.Bytes(), &resp)
		return resp.Id
	}

	testCases := []struct {
		name           string
		setup          func(t *testing.T) string
		expectedStatus int
		checkResponse  func(t *testing.T, body []byte)
	}{
		{
			name: "Get existing todo",
			setup: func(t *testing.T) string {
				return createTodo(t, "Test todo").String()
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, body []byte) {
				var resp todo.Todo
				if err := json.Unmarshal(body, &resp); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if resp.Title != "Test todo" {
					t.Errorf("Expected title 'Test todo', got '%s'", resp.Title)
				}
			},
		},
		{
			name: "Edge case: Get non-existent todo returns 404",
			setup: func(t *testing.T) string {
				return uuid.New().String()
			},
			expectedStatus: http.StatusNotFound,
			checkResponse: func(t *testing.T, body []byte) {
				var resp todo.Error
				if err := json.Unmarshal(body, &resp); err != nil {
					t.Fatalf("Failed to unmarshal error response: %v", err)
				}
				if resp.Code != handlers.ErrCodeNotFound.Code {
					t.Errorf("Expected error code %s, got %s", handlers.ErrCodeNotFound.Code, resp.Code)
				}
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			todoID := tc.setup(t)

			req := httptest.NewRequest(http.MethodGet, "/api/todos/"+todoID, nil)
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			if rec.Code != tc.expectedStatus {
				t.Errorf("Expected status %d, got %d. Body: %s", tc.expectedStatus, rec.Code, rec.Body.String())
			}
			if tc.checkResponse != nil {
				tc.checkResponse(t, rec.Body.Bytes())
			}
		})
	}
}

// Helper functions
func boolPtr(b bool) *bool {
	return &b
}

func strPtr(s string) *string {
	return &s
}
