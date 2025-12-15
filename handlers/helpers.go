package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"todo-api/api/gen/todo"
)

var hideErrorDetails = false

// SetHideErrorDetails controls whether error details are hidden in responses
func SetHideErrorDetails(hide bool) {
	hideErrorDetails = hide
}

// RespondWithJSON writes a JSON response with the given status code
func RespondWithJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload != nil {
		json.NewEncoder(w).Encode(payload)
	}
}

// RespondWithError writes an error response
func RespondWithError(w http.ResponseWriter, errCode ErrorCode, err error) {
	response := todo.Error{
		Code:    errCode.Code,
		Message: errCode.Message,
	}

	if !hideErrorDetails && err != nil {
		details := err.Error()
		response.Details = &details
	}

	RespondWithJSON(w, errCode.HTTPStatus, response)
}

// ErrorHandlerFunc handles errors from strict handlers (used by oapi-codegen)
func ErrorHandlerFunc(w http.ResponseWriter, r *http.Request, err error) {
	HandleServiceError(w, err)
}

// HandleServiceError maps service errors to HTTP error codes and responds
func HandleServiceError(w http.ResponseWriter, err error) {
	// Check context errors first
	if errors.Is(err, context.Canceled) {
		RespondWithError(w, ErrorCode{
			Code:       "REQUEST_CANCELED",
			Message:    "Request was canceled",
			HTTPStatus: 499, // Client Closed Request
		}, err)
		return
	}
	if errors.Is(err, context.DeadlineExceeded) {
		RespondWithError(w, ErrorCode{
			Code:       "TIMEOUT",
			Message:    "Request timed out",
			HTTPStatus: http.StatusGatewayTimeout,
		}, err)
		return
	}

	// Check service errors
	for _, errCode := range allErrorCodes {
		if errCode.ServiceErr != nil && errors.Is(err, errCode.ServiceErr) {
			RespondWithError(w, errCode, err)
			return
		}
	}

	// Default to internal error
	RespondWithError(w, ErrCodeInternalError, err)
}
