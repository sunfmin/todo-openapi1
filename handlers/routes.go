package handlers

import (
	"net/http"

	"todo-api/api/gen/todo"
)

// RouterBuilder builds the HTTP router
type RouterBuilder struct {
	handler     todo.StrictServerInterface
	middlewares []todo.StrictMiddlewareFunc
}

// NewRouter creates a new router builder
func NewRouter(handler todo.StrictServerInterface) *RouterBuilder {
	return &RouterBuilder{
		handler:     handler,
		middlewares: []todo.StrictMiddlewareFunc{},
	}
}

// WithMiddlewares adds middlewares to the router
func (rb *RouterBuilder) WithMiddlewares(middlewares ...todo.StrictMiddlewareFunc) *RouterBuilder {
	rb.middlewares = append(rb.middlewares, middlewares...)
	return rb
}

// Build creates the HTTP handler
func (rb *RouterBuilder) Build() http.Handler {
	strictHandler := todo.NewStrictHandler(rb.handler, rb.middlewares)
	return todo.HandlerFromMux(strictHandler, http.NewServeMux())
}
