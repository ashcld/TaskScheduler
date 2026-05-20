package handlers

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"

	"github.com/golang-jwt/jwt/v5"
)

func authMiddleware(password string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if len(password) > 0 {
				cookie, err := r.Cookie("token")
				if err != nil {
					http.Error(w, "authentication required", http.StatusUnauthorized)
					return
				}

				tokenStr := cookie.Value
				claims := jwt.MapClaims{}

				token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
					if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
						return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
					}
					return []byte(password), nil
				})

				if err != nil || !token.Valid {
					http.Error(w, "authentication required", http.StatusUnauthorized)
					return
				}

				hash := sha256.Sum256([]byte(password))
				expectedHash := hex.EncodeToString(hash[:])

				if claims["hash"] != expectedHash {
					http.Error(w, "authentication required", http.StatusUnauthorized)
					return
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}
