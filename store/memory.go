package store

import (
	"sync"
	"time"

	"go-todo-api/models"
)

// MemoryStore implements an in-memory todo store
type MemoryStore struct {
	mu    sync.RWMutex
	todos map[int]models.Todo
	nextID int
}

// NewMemoryStore creates a new in-memory todo store
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		todos:  make(map[int]models.Todo),
		nextID: 1,
	}
}

// CreateTodo creates a new todo
func (s *MemoryStore) CreateTodo(title string) models.Todo {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	todo := models.Todo{
		ID:        s.nextID,
		Title:     title,
		Done:      false,
		CreatedAt: now,
		UpdatedAt: now,
	}

	s.todos[s.nextID] = todo
	s.nextID++

	return todo
}

// GetTodo retrieves a todo by ID
func (s *MemoryStore) GetTodo(id int) (models.Todo, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	todo, exists := s.todos[id]
	return todo, exists
}

// GetAllTodos retrieves all todos
func (s *MemoryStore) GetAllTodos() []models.Todo {
	s.mu.RLock()
	defer s.mu.RUnlock()

	todos := make([]models.Todo, 0, len(s.todos))
	for _, todo := range s.todos {
		todos = append(todos, todo)
	}

	return todos
}

// UpdateTodo updates an existing todo
func (s *MemoryStore) UpdateTodo(id int, title string, done *bool) (models.Todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	todo, exists := s.todos[id]
	if !exists {
		return models.Todo{}, false
	}

	if title != "" {
		todo.Title = title
	}
	if done != nil {
		todo.Done = *done
	}
	todo.UpdatedAt = time.Now()

	s.todos[id] = todo
	return todo, true
}

// DeleteTodo deletes a todo by ID
func (s *MemoryStore) DeleteTodo(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, exists := s.todos[id]
	if exists {
		delete(s.todos, id)
	}
	return exists
}
