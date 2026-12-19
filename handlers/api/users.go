package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/hamstersnore/chirpy/internal/config"
)

type createUserRequest struct {
	Email string `json:"email"`
}

type createUserResponse struct {
	Id        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
}

func HandlerCreateUser(w http.ResponseWriter, r *http.Request, cfg *config.ApiConfig) {
	decoder := json.NewDecoder(r.Body)
	var req createUserRequest
	err := decoder.Decode(&req)
	if err != nil {
		respondWithJSON(w, http.StatusBadRequest, "Not expected content", nil)
		return
	}
	user, err := cfg.Db.CreateUser(r.Context(), req.Email)
	if err != nil {
		respondWithJSON(w, http.StatusInternalServerError, "Error inserting user in DB", nil)
		return
	}
	res := createUserResponse{
		Id:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
	}
	respondWithJSON(w, http.StatusCreated, res, nil)
}
