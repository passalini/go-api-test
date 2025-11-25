package models

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestTodoJSONMarshalling(t *testing.T) {
	now := time.Now()
	todo := Todo{
		ID:        "123",
		Title:     "Test Title",
		Done:      true,
		CreatedAt: now,
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(todo)
	assert.NoError(t, err)

	// Unmarshal back to struct
	var newTodo Todo
	err = json.Unmarshal(jsonData, &newTodo)
	assert.NoError(t, err)

	// Compare structs
	// Note: Time comparison can be tricky due to precision.
	// We compare them separately.
	assert.Equal(t, todo.ID, newTodo.ID)
	assert.Equal(t, todo.Title, newTodo.Title)
	assert.Equal(t, todo.Done, newTodo.Done)
	assert.WithinDuration(t, todo.CreatedAt, newTodo.CreatedAt, time.Second)
}
