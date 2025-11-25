package main

import (
	"net/http"
	"todo-api/internal/api"
)

func main() {
	println("🚀 Subindo servidor na porta 8080...")

	config := api.Config{
		EnableLogger:    true,
		EnableRecoverer: true,
	}
	r := api.NewRouter(config)
	http.ListenAndServe(":8080", r)
}
