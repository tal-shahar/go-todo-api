package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"go-todo-api/models"
)

// TodoStore interface defines the contract for todo storage
type TodoStore interface {
	CreateTodo(title string) models.Todo
	GetTodo(id int) (models.Todo, bool)
	GetAllTodos() []models.Todo
	UpdateTodo(id int, title string, done *bool) (models.Todo, bool)
	DeleteTodo(id int) bool
}

// TodoHandler handles todo-related HTTP requests
type TodoHandler struct {
	store TodoStore
}

// NewTodoHandler creates a new todo handler
func NewTodoHandler(store TodoStore) *TodoHandler {
	return &TodoHandler{
		store: store,
	}
}

// GetTodo handles GET /todos/{id}
func (h *TodoHandler) GetTodo(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.writeError(w, "Invalid ID format", http.StatusBadRequest)
		return
	}

	todo, exists := h.store.GetTodo(id)
	if !exists {
		h.writeError(w, "Todo not found", http.StatusNotFound)
		return
	}

	h.writeJSON(w, todo, http.StatusOK)
}

// GetAllTodos handles GET /todos
func (h *TodoHandler) GetAllTodos(w http.ResponseWriter, r *http.Request) {
	todos := h.store.GetAllTodos()
	h.writeJSON(w, todos, http.StatusOK)
}

// CreateTodo handles POST /todos
func (h *TodoHandler) CreateTodo(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	var req models.CreateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}

	// Validate title
	if req.Title == "" {
		h.writeError(w, "Title is required", http.StatusBadRequest)
		return
	}

	// Simulate bounded work that respects cancellation
	select {
	case <-time.After(100 * time.Millisecond):
	case <-ctx.Done():
		h.writeError(w, "Request canceled", http.StatusRequestTimeout)
		return
	}

	todo := h.store.CreateTodo(req.Title)
	h.writeJSON(w, todo, http.StatusCreated)
}

// UpdateTodo handles PUT /todos/{id}
func (h *TodoHandler) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.writeError(w, "Invalid ID format", http.StatusBadRequest)
		return
	}

	var req models.UpdateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}

	todo, updated := h.store.UpdateTodo(id, req.Title, req.Done)
	if !updated {
		h.writeError(w, "Todo not found", http.StatusNotFound)
		return
	}

	h.writeJSON(w, todo, http.StatusOK)
}

// DeleteTodo handles DELETE /todos/{id}
func (h *TodoHandler) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.writeError(w, "Invalid ID format", http.StatusBadRequest)
		return
	}

	deleted := h.store.DeleteTodo(id)
	if !deleted {
		h.writeError(w, "Todo not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// writeJSON writes a JSON response
func (h *TodoHandler) writeJSON(w http.ResponseWriter, v any, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// writeError writes an error JSON response
func (h *TodoHandler) writeError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	
	errorResp := models.ErrorResponse{
		Error:   http.StatusText(status),
		Message: message,
	}
	json.NewEncoder(w).Encode(errorResp)
}
