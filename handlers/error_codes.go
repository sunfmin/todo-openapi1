package handlers

import (
	"net/http"

	"todo-api/services"
)

// ErrorCode represents an HTTP error response
type ErrorCode struct {
	Code       string
	Message    string
	HTTPStatus int
	ServiceErr error // Maps to service layer error
}

// Error codes
var (
	ErrCodeNotFound = ErrorCode{
		Code:       "NOT_FOUND",
		Message:    "Resource not found",
		HTTPStatus: http.StatusNotFound,
		ServiceErr: services.ErrTodoNotFound,
	}
	ErrCodeInvalidInput = ErrorCode{
		Code:       "INVALID_INPUT",
		Message:    "Invalid input provided",
		HTTPStatus: http.StatusBadRequest,
		ServiceErr: services.ErrInvalidTitle,
	}
	ErrCodeTitleTooLong = ErrorCode{
		Code:       "TITLE_TOO_LONG",
		Message:    "Title exceeds maximum length",
		HTTPStatus: http.StatusBadRequest,
		ServiceErr: services.ErrTitleTooLong,
	}
	ErrCodeInternalError = ErrorCode{
		Code:       "INTERNAL_ERROR",
		Message:    "Internal server error",
		HTTPStatus: http.StatusInternalServerError,
		ServiceErr: nil,
	}
	ErrCodeBadRequest = ErrorCode{
		Code:       "BAD_REQUEST",
		Message:    "Bad request",
		HTTPStatus: http.StatusBadRequest,
		ServiceErr: nil,
	}
)

// allErrorCodes contains all error codes for mapping
var allErrorCodes = []ErrorCode{
	ErrCodeNotFound,
	ErrCodeInvalidInput,
	ErrCodeTitleTooLong,
}
