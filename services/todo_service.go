package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"todo-api/api/gen/todo"
	"todo-api/internal/models"
)

// TodoServer implements todo.StrictServerInterface directly
// This IS the service layer for OpenAPI projects - no separate interface needed
type TodoServer struct {
	db *gorm.DB
}

// TodoServerBuilder builds a TodoServer
type TodoServerBuilder struct {
	db *gorm.DB
}

// NewTodoServer creates a new TodoServerBuilder
func NewTodoServer(db *gorm.DB) *TodoServerBuilder {
	return &TodoServerBuilder{db: db}
}

// Build creates the TodoServer
func (b *TodoServerBuilder) Build() *TodoServer {
	return &TodoServer{db: b.db}
}

// Ensure TodoServer implements StrictServerInterface
var _ todo.StrictServerInterface = (*TodoServer)(nil)

// CreateTodo implements StrictServerInterface.CreateTodo
func (s *TodoServer) CreateTodo(ctx context.Context, request todo.CreateTodoRequestObject) (todo.CreateTodoResponseObject, error) {
	req := request.Body

	// Validate title
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, fmt.Errorf("create todo: %w", ErrInvalidTitle)
	}
	if len(title) > 500 {
		return nil, fmt.Errorf("create todo: %w", ErrTitleTooLong)
	}

	// Set default completed value
	completed := false
	if req.Completed != nil {
		completed = *req.Completed
	}

	// Create model
	model := &models.Todo{
		ID:        uuid.New(),
		Title:     title,
		Completed: completed,
	}

	// Save to database
	if err := s.db.WithContext(ctx).Create(model).Error; err != nil {
		return nil, fmt.Errorf("create todo: %w", err)
	}

	return todo.CreateTodo201JSONResponse(*modelToAPI(model)), nil
}

// ListTodos implements StrictServerInterface.ListTodos
func (s *TodoServer) ListTodos(ctx context.Context, request todo.ListTodosRequestObject) (todo.ListTodosResponseObject, error) {
	var todoModels []models.Todo
	if err := s.db.WithContext(ctx).Order("created_at DESC").Find(&todoModels).Error; err != nil {
		return nil, fmt.Errorf("list todos: %w", err)
	}

	todos := make([]todo.Todo, len(todoModels))
	for i, m := range todoModels {
		todos[i] = *modelToAPI(&m)
	}
	return todo.ListTodos200JSONResponse(todos), nil
}

// GetTodo implements StrictServerInterface.GetTodo
func (s *TodoServer) GetTodo(ctx context.Context, request todo.GetTodoRequestObject) (todo.GetTodoResponseObject, error) {
	var model models.Todo
	if err := s.db.WithContext(ctx).First(&model, "id = ?", uuid.UUID(request.Id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("get todo: %w", ErrTodoNotFound)
		}
		return nil, fmt.Errorf("get todo: %w", err)
	}
	return todo.GetTodo200JSONResponse(*modelToAPI(&model)), nil
}

// UpdateTodo implements StrictServerInterface.UpdateTodo
func (s *TodoServer) UpdateTodo(ctx context.Context, request todo.UpdateTodoRequestObject) (todo.UpdateTodoResponseObject, error) {
	var model models.Todo
	if err := s.db.WithContext(ctx).First(&model, "id = ?", uuid.UUID(request.Id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("update todo: %w", ErrTodoNotFound)
		}
		return nil, fmt.Errorf("update todo: %w", err)
	}

	req := request.Body

	// Update fields if provided
	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" {
			return nil, fmt.Errorf("update todo: %w", ErrInvalidTitle)
		}
		if len(title) > 500 {
			return nil, fmt.Errorf("update todo: %w", ErrTitleTooLong)
		}
		model.Title = title
	}
	if req.Completed != nil {
		model.Completed = *req.Completed
	}

	if err := s.db.WithContext(ctx).Save(&model).Error; err != nil {
		return nil, fmt.Errorf("update todo: %w", err)
	}

	return todo.UpdateTodo200JSONResponse(*modelToAPI(&model)), nil
}

// DeleteTodo implements StrictServerInterface.DeleteTodo
func (s *TodoServer) DeleteTodo(ctx context.Context, request todo.DeleteTodoRequestObject) (todo.DeleteTodoResponseObject, error) {
	result := s.db.WithContext(ctx).Delete(&models.Todo{}, "id = ?", uuid.UUID(request.Id))
	if result.Error != nil {
		return nil, fmt.Errorf("delete todo: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, fmt.Errorf("delete todo: %w", ErrTodoNotFound)
	}
	return todo.DeleteTodo204Response{}, nil
}

// modelToAPI converts a GORM model to API type
func modelToAPI(m *models.Todo) *todo.Todo {
	return &todo.Todo{
		Id:        m.ID,
		Title:     m.Title,
		Completed: m.Completed,
	}
}
