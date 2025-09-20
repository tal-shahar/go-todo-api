package routes

import (
	"net/http"

	"go-todo-api/handlers"
)

// SetupRoutes configures all application routes
func SetupRoutes(todoHandler *handlers.TodoHandler, healthHandler *handlers.HealthHandler) *http.ServeMux {
	mux := http.NewServeMux()

	// Health check endpoint
	mux.HandleFunc("GET /health", healthHandler.GetHealth)

	// Todo endpoints - using Go 1.22+ pattern matching
	mux.HandleFunc("GET /todos", todoHandler.GetAllTodos)
	mux.HandleFunc("POST /todos", todoHandler.CreateTodo)
	mux.HandleFunc("GET /todos/{id}", todoHandler.GetTodo)
	mux.HandleFunc("PUT /todos/{id}", todoHandler.UpdateTodo)
	mux.HandleFunc("DELETE /todos/{id}", todoHandler.DeleteTodo)

	return mux
}
