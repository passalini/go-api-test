package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"todo-api/internal/models"

	"github.com/stretchr/testify/assert"
)

func TestCreateTodo(t *testing.T) {
	handler := NewTodoHandler()
	payload := []byte(`{"title": "Teste Unitário", "done": false}`)

	req, _ := http.NewRequest("POST", "/todos", bytes.NewBuffer(payload))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	handler.Create(rr, req)

	assert.Equal(t, http.StatusCreated, rr.Code)
	assert.Contains(t, rr.Body.String(), "Teste Unitário")
}

func TestListTodos(t *testing.T) {
	handler := NewTodoHandler()
	handler.Todos = append(handler.Todos, models.Todo{ID: "1", Title: "Mock", Done: true})

	req, _ := http.NewRequest("GET", "/todos", nil)
	rr := httptest.NewRecorder()

	handler.List(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var list []models.Todo
	json.Unmarshal(rr.Body.Bytes(), &list)
	assert.Len(t, list, 1)
}
