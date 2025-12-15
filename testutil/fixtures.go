package testutil

import (
	"github.com/google/uuid"
	"gorm.io/gorm"

	"todo-api/internal/models"
)

// CreateTestTodo creates a test todo with default values
func CreateTestTodo(db *gorm.DB, title string, completed bool) *models.Todo {
	todo := &models.Todo{
		ID:        uuid.New(),
		Title:     title,
		Completed: completed,
	}
	db.Create(todo)
	return todo
}

// CreateTestTodoWithDefaults creates a test todo with default title and completed=false
func CreateTestTodoWithDefaults(db *gorm.DB) *models.Todo {
	return CreateTestTodo(db, "Test Todo", false)
}
