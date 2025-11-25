package handlers

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"

	"todo-api/internal/models"
)

// Estrutura para segurar as dependências (Banco, Cache, etc)
type TodoHandler struct {
	// aqui entraria a conexão com DB
	Todos []models.Todo
	Mu    sync.Mutex
}

// "Construtor"
func NewTodoHandler() *TodoHandler {
	return &TodoHandler{
		Todos: []models.Todo{},
	}
}

func (h *TodoHandler) List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	h.Mu.Lock()
	defer h.Mu.Unlock()
	json.NewEncoder(w).Encode(h.Todos)
}

func (h *TodoHandler) Create(w http.ResponseWriter, r *http.Request) {
	var newTodo models.Todo
	if err := json.NewDecoder(r.Body).Decode(&newTodo); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	newTodo.ID = uuid.NewString()
	newTodo.CreatedAt = time.Now()

	h.Mu.Lock()
	h.Todos = append(h.Todos, newTodo)
	h.Mu.Unlock()

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newTodo)
}
