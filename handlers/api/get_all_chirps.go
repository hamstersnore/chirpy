package api

import (
	"net/http"

	"github.com/hamstersnore/chirpy/internal/config"
	"github.com/hamstersnore/chirpy/models"
)

func HandlerGetAllChirps(w http.ResponseWriter, r *http.Request, cfg *config.ApiConfig) {
	chirps, err := cfg.Db.GetAllChirps(r.Context())
	if err != nil {
		respondWithJSON(w, http.StatusInternalServerError, baseErrorResponse{Error: "Something went wrong"}, err)
		return
	}
	var res []models.Chirp
	for i := range chirps {
		c := models.Chirp{
			Id:        chirps[i].ID,
			CreatedAt: chirps[i].CreatedAt,
			UpdatedAt: chirps[i].UpdatedAt,
			Body:      chirps[i].Body,
			UserId:    chirps[i].UserID,
		}
		res = append(res, c)
	}
	respondWithJSON(w, http.StatusOK, res, nil)
}
