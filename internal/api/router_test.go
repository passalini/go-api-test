package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewRouter(t *testing.T) {
	config := Config{
		EnableLogger:    false,
		EnableRecoverer: false,
	}
	r := NewRouter(config)

	ts := httptest.NewServer(r)
	defer ts.Close()

	// Check /unknow GET
	resp, err := http.Get(ts.URL + "/unknow")
	assert.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	// Check /todos GET
	resp, err = http.Get(ts.URL + "/todos")
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Check /todos POST
	resp, err = http.Post(ts.URL+"/todos", "application/json", nil)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode) // Bad request because of nil body
}
