package api

import (
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"todo-api/internal/handlers"
)

type Config struct {
	EnableLogger    bool
	EnableRecoverer bool
	Timeout         time.Duration
}

func NewRouter(config Config) *chi.Mux {
	r := chi.NewRouter()

	if config.EnableLogger {
		r.Use(middleware.Logger)
	}
	if config.EnableRecoverer {
		r.Use(middleware.Recoverer)
	}

	timeout := 60 * time.Second
	if config.Timeout > 0 {
		timeout = config.Timeout
	}
	r.Use(middleware.Timeout(timeout))

	todoHandler := handlers.NewTodoHandler()

	r.Get("/todos", todoHandler.List)
	r.Post("/todos", todoHandler.Create)

	return r
}
