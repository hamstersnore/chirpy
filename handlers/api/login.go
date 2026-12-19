package api

import (
	"encoding/json"
	"net/http"

	"github.com/hamstersnore/chirpy/internal/auth"
	"github.com/hamstersnore/chirpy/internal/config"
	"github.com/hamstersnore/chirpy/models"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func HandlerLogin(w http.ResponseWriter, r *http.Request, cfg *config.ApiConfig) {
	var req loginRequest
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&req)
	if err != nil {
		errorMsg := "Bad Request"
		respondWithJSON(w, http.StatusBadRequest, baseErrorResponse{error: errorMsg}, err)
		return
	}
	user, err := cfg.Db.GetUserByEmail(r.Context(), req.Email)
	if err != nil {
		msg := "User not found"
		res := baseErrorResponse{
			error: msg,
		}
		respondWithJSON(w, http.StatusNotFound, res, err)
		return
	}

	ok, err := auth.CheckPasswordHash(req.Password, user.HashedPassword)

	if err != nil {
		msg := "Something went wrong"
		res := baseErrorResponse{
			error: msg,
		}
		respondWithJSON(w, http.StatusInternalServerError, res, err)
		return
	}

	if !ok {
		res := baseErrorResponse{
			error: "Unauthorized",
		}
		respondWithJSON(w, http.StatusUnauthorized, res, nil)
		return
	}

	res := models.User{
		Id:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
	}
	respondWithJSON(w, http.StatusOK, res, nil)
}
