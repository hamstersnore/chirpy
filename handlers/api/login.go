package api

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/hamstersnore/chirpy/internal/auth"
	"github.com/hamstersnore/chirpy/internal/config"
)

type loginRequest struct {
	Email            string `json:"email"`
	Password         string `json:"password"`
	ExpiresInSeconds int    `json:"expires_in_seconds"`
}

type loginResponse struct {
	Id        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
	Token     string    `json:"token"`
}

func HandlerLogin(w http.ResponseWriter, r *http.Request, cfg *config.ApiConfig) {
	var req loginRequest
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&req)
	if err != nil {
		errorMsg := "Bad Request"
		respondWithJSON(w, http.StatusBadRequest, baseErrorResponse{Error: errorMsg}, err)
		return
	}
	user, err := cfg.Db.GetUserByEmail(r.Context(), req.Email)
	if err != nil {
		msg := "User not found"
		res := baseErrorResponse{
			Error: msg,
		}
		respondWithJSON(w, http.StatusNotFound, res, err)
		return
	}

	ok, err := auth.CheckPasswordHash(req.Password, user.HashedPassword)

	if err != nil {
		msg := "Something went wrong"
		res := baseErrorResponse{
			Error: msg,
		}
		respondWithJSON(w, http.StatusInternalServerError, res, err)
		return
	}

	if !ok {
		res := baseErrorResponse{
			Error: "Unauthorized",
		}
		respondWithJSON(w, http.StatusUnauthorized, res, nil)
		return
	}

	if req.ExpiresInSeconds == 0 {
		req.ExpiresInSeconds = 3600
	}
	min_seconds := math.Min(float64(req.ExpiresInSeconds), 3600.0)
	duration, err := time.ParseDuration(fmt.Sprintf("%gs", min_seconds))
	if err != nil {
		respondWithJSON(w, http.StatusBadRequest, baseErrorResponse{Error: "Error parsing token duration"}, err)
		return
	}
	jwt, err := auth.MakeJWT(user.ID, cfg.JwtSecret, duration)
	if err != nil {
		respondWithJSON(w, http.StatusInternalServerError, baseErrorResponse{Error: "Error creating token"}, err)
		return
	}

	res := loginResponse{
		Id:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
		Token:     jwt,
	}
	respondWithJSON(w, http.StatusOK, res, nil)
}
