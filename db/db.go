package db

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Init() {
	var err error
	DB, err = sql.Open("postgres", "postgres://user:password@localhost:5432/wild_llamas?sslmode=disable")
	if err != nil {
		log.Fatal("failed to connect to database:", err)
	}
	if err := DB.Ping(); err != nil {
		log.Fatal("cannot ping database:", err)
	}
	log.Println("Connected to DB")
}