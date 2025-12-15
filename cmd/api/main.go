package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"todo-api/api/gen/todo"
	"todo-api/handlers"
	"todo-api/internal/config"
	"todo-api/services"
)

func main() {
	cfg := config.Load()

	// Set error details visibility
	handlers.SetHideErrorDetails(cfg.HideErrorDetails)

	// Connect to database
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Run migrations
	if err := services.AutoMigrate(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Create todo server - implements StrictServerInterface directly
	todoServer := services.NewTodoServer(db).Build()

	// Create strict handler with error handling
	strictHandler := todo.NewStrictHandlerWithOptions(todoServer, nil, todo.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  handlers.ErrorHandlerFunc,
		ResponseErrorHandlerFunc: handlers.ErrorHandlerFunc,
	})

	// Setup routes
	mux := http.NewServeMux()
	todo.HandlerFromMux(strictHandler, mux)

	// Create HTTP server
	httpServer := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: handlers.LoggingMiddleware(mux),
	}

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		log.Println("Shutting down server...")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := httpServer.Shutdown(ctx); err != nil {
			log.Printf("Server shutdown error: %v", err)
		}
	}()

	log.Printf("Server starting on port %s", cfg.Port)
	if err := httpServer.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatalf("Server error: %v", err)
	}
	log.Println("Server stopped")
}
