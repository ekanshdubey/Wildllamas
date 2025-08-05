package auth

import (
	"time"
	"github.com/dgrijalva/jwt-go"
)

var secretKey = []byte("pass") // Replace with env-based value in prod

func GenerateToken(userID string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
	})
	return token.SignedString(secretKey)
}
