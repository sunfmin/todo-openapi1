package services

import "errors"

// Sentinel errors for the todo service
var (
	ErrTodoNotFound = errors.New("todo not found")
	ErrInvalidTitle = errors.New("title cannot be empty")
	ErrTitleTooLong = errors.New("title cannot exceed 500 characters")
)
