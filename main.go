package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"ekansh/db"
	"ekansh/mailer"
	"ekansh/middleware"
	"ekansh/handlers"
)

func main() {
	db.Init()
	mailer.StartNotifier()

	r := chi.NewRouter()
	r.Group(func(r chi.Router) {
		r.Post("/login", handlers.LoginHandler)
		r.Post("/users", handlers.RegisterUserHandler)
	})

	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware)
		r.Post("/llamas", handlers.CreateLlamaHandler)
		r.Post("/llamas/{id}/sightings", handlers.CreateSightingHandler)
	})

	r.Get("/llamas", handlers.ListLlamasHandler)
	r.Get("/llamas/{id}/sightings", handlers.ListSightingHandler)

	log.Println("REST API started on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}