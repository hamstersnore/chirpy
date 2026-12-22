package api

import (
	"net/http"
	"strings"

	"github.com/hamstersnore/chirpy/internal/config"
)

func HandlerRevoke(w http.ResponseWriter, r *http.Request, cfg *config.ApiConfig) {
	authorizationHeader := r.Header.Get("Authorization")
	token := strings.ReplaceAll(authorizationHeader, "Bearer ", "")
	err := cfg.Db.SetTokenAsRevoked(r.Context(), token)
	if err != nil {
		respondWithJSON(w, http.StatusBadRequest, baseErrorResponse{Error: "Bad Request"}, err)
		return
	}
	respondWithJSON(w, http.StatusNoContent, nil, nil)
}
