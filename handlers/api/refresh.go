package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/hamstersnore/chirpy/internal/auth"
	"github.com/hamstersnore/chirpy/internal/config"
)

type refreshResponse struct {
	Token string `json:"token"`
}

func HandlerRefresh(w http.ResponseWriter, r *http.Request, cfg *config.ApiConfig) {
	authorizationHeader := r.Header.Get("Authorization")
	refresh_token := strings.ReplaceAll(authorizationHeader, "Bearer ", "")
	userId, err := cfg.Db.GetUserFromRefreshToken(r.Context(), refresh_token)
	if err != nil {
		respondWithJSON(w, http.StatusUnauthorized, baseErrorResponse{Error: "Invalid refresh_token"}, err)
		return
	}
	duration, err := time.ParseDuration("1h")
	jwt, err := auth.MakeJWT(userId, cfg.JwtSecret, duration)
	if err != nil {
		respondWithJSON(w, http.StatusUnauthorized, baseErrorResponse{Error: "Error creating jwt"}, err)
		return
	}
	respondWithJSON(w, http.StatusOK, refreshResponse{Token: jwt}, nil)
}
