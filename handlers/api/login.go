package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/hamstersnore/chirpy/internal/auth"
	"github.com/hamstersnore/chirpy/internal/config"
	"github.com/hamstersnore/chirpy/internal/database"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	Id           uuid.UUID `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Email        string    `json:"email"`
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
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

	duration, err := time.ParseDuration("1h")
	if err != nil {
		respondWithJSON(w, http.StatusBadRequest, baseErrorResponse{Error: "Error parsing token duration"}, err)
		return
	}
	jwt, err := auth.MakeJWT(user.ID, cfg.JwtSecret, duration)
	if err != nil {
		respondWithJSON(w, http.StatusInternalServerError, baseErrorResponse{Error: "Error creating token"}, err)
		return
	}

	refreshToken := auth.MakeRefreshToken()
	duration, err = time.ParseDuration(fmt.Sprintf("%dh", 60*24))
	if err != nil {
		respondWithJSON(w, http.StatusInternalServerError, baseErrorResponse{Error: "Error parsing duration"}, err)
		return
	}
	p := database.InsertRefreshTokenParams{
		Token:     refreshToken,
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(duration),
	}
	err = cfg.Db.InsertRefreshToken(r.Context(), p)
	if err != nil {
		respondWithJSON(w, http.StatusInternalServerError, baseErrorResponse{Error: "Error inserting refresh token in database"}, err)
		return
	}

	res := loginResponse{
		Id:           user.ID,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
		Email:        user.Email,
		Token:        jwt,
		RefreshToken: refreshToken,
	}
	respondWithJSON(w, http.StatusOK, res, nil)
}
