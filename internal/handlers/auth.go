package handlers

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"

	"github.com/ashcld/FinalProject.git/internal/config"
	"github.com/golang-jwt/jwt/v5"
)

type auth struct {
	Password string `json:"password"`
}

func signIn(cfg *config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req auth

		if cfg.Password == "" {
			sendError(w, "authentication is disabled", http.StatusBadRequest)
			return
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			sendError(w, "invalid JSON format", http.StatusBadRequest)
			return
		}

		if cfg.Password != "" && req.Password != cfg.Password {
			sendError(w, "incorrect password", http.StatusUnauthorized)
			return
		}

		hash := sha256.Sum256([]byte(cfg.Password))
		hexHash := hex.EncodeToString(hash[:])

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"hash": hexHash,
			"exp":  time.Now().Add(time.Hour * 8).Unix(),
		})

		signedToken, err := token.SignedString([]byte(cfg.Password))
		if err != nil {
			sendError(w, "token generation error", http.StatusInternalServerError)
			return
		}

		sendJSON(w, http.StatusOK, map[string]string{"token": signedToken})
	}
}
