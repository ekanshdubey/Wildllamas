package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"ekansh/db"
)

func main() {
	db.Init()

	r := chi.NewRouter()


	log.Println("REST API started on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
