package models

import (
	"database/sql"
	"errors"
	"ekansh/internal/db"
	"ekansh/internal/utils"
	"github.com/google/uuid"
)

type User struct {
	ID       string
	Username string
	Email    string
	Password string
}

func CreateUser(username, email, password string) (*User, error) {
	hash, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}
	id := uuid.New().String()
	_, err = db.DB.Exec(`INSERT INTO users (id, username, email, password) VALUES ($1, $2, $3, $4)`, id, username, email, hash)
	if err != nil {
		return nil, err
	}
	return &User{ID: id, Username: username, Email: email, Password: hash}, nil
}

func AuthenticateUser(email, password string) (*User, error) {
	var u User
	err := db.DB.QueryRow(`SELECT id, username, email, password FROM users WHERE email = $1`, email).
		Scan(&u.ID, &u.Username, &u.Email, &u.Password)
	if err != nil {
		return nil, err
	}
	if !utils.CheckPasswordHash(password, u.Password) {
		return nil, errors.New("incorrect password")
	}
	return &u, nil
}