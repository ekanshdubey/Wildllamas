package auth

import (
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtKey = getJWTKey()

func getJWTKey() []byte {
	key := os.Getenv("JWT_SECRET")
	if key == "" {
		// Fallback for development - should be set in production
		key = "wildllama_secret_change_in_production"
	}
	return []byte(key)
}

type Claims struct {
	UserID string `json:"userId"`
	jwt.RegisteredClaims
}

func GenerateToken(userID string) (string, error) {
	expires := time.Now().Add(24 * time.Hour)
	claims := &Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expires),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtKey)
}

func ValidateToken(r *http.Request) (*Claims, error) {
	tokenStr := r.Header.Get("Authorization")
	if tokenStr == "" {
		return nil, http.ErrNoCookie
	}
	token, err := jwt.ParseWithClaims(tokenStr[len("Bearer "):], &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return jwtKey, nil
	})
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, err
}
