package api

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/hamstersnore/chirpy/internal/config"
	"github.com/hamstersnore/chirpy/models"
)

func HandlerGetChirp(w http.ResponseWriter, r *http.Request, cfg *config.ApiConfig) {
	chirpId := r.PathValue("chirpId")
	if chirpId == "" {
		respondWithJSON(w, http.StatusBadRequest, baseErrorResponse{Error: "Bad request"}, errors.New("path parameters empty"))
		return
	}
	id, err := uuid.Parse(chirpId)
	if err != nil {
		respondWithJSON(w, http.StatusBadRequest, baseErrorResponse{Error: "UUID bad form"}, err)
		return
	}
	chirp, err := cfg.Db.GetChirpById(r.Context(), id)
	if err != nil {
		respondWithJSON(w, http.StatusNotFound, baseErrorResponse{Error: "Something went wrong"}, err)
		return
	}
	res := models.Chirp{
		Id:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserId:    chirp.UserID,
	}
	respondWithJSON(w, http.StatusOK, res, nil)
}
