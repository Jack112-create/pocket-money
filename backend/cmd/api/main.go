package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	"pocket-money/backend/internal/health"
)

func main() {
	router := chi.NewRouter()

	router.Get("/health", health.Handler)

	server := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	log.Println("API server listening on :8080")

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
