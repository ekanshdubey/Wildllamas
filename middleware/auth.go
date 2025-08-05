package middleware

import (
	"context"
	"net/http"

	"ekansh/auth"
)

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, err := auth.ValidateToken(r)
		if err == nil {
			r = r.WithContext(context.WithValue(r.Context(), "userID", claims.UserID))
		}
		next.ServeHTTP(w, r)
	})
}