package main

import (
	"log"
	"net/http"

	"github.com/alvesph/challenge-find-climate/configs"
	"github.com/alvesph/challenge-find-climate/internal/interface/https"
	"github.com/go-chi/chi"
)

func main() {
	cfg, err := configs.LoadConfig(".")
	if err != nil {
		log.Fatalf("Error loading configuration: %v", err)
	}

	r := chi.NewRouter()
	r.Get("/", https.RenderTemplate)
	r.Get("/buscar", https.BuscarClimaHandler)

	log.Printf("REST API up on http://localhost:%s", cfg.ServerPort)
	http.ListenAndServe(":"+cfg.ServerPort, r)
}
