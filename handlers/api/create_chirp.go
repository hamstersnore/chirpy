package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/hamstersnore/chirpy/internal/config"
	"github.com/hamstersnore/chirpy/internal/database"
	"github.com/hamstersnore/chirpy/models"
)

type createChirpRequest struct {
	Body   string    `json:"body"`
	UserId uuid.UUID `json:"user_id"`
}

func HandlerCreateChirp(w http.ResponseWriter, r *http.Request, cfg *config.ApiConfig) {
	decoder := json.NewDecoder(r.Body)
	var req createChirpRequest
	err := decoder.Decode(&req)
	if err != nil {
		respondWithJSON(w, http.StatusBadRequest, baseErrorResponse{error: "Invalid request"}, err)
		return
	}
	cleanedMsg, err := validateChirp(req.Body)
	if err != nil {
		respondWithJSON(w, http.StatusBadRequest, baseErrorResponse{error: err.Error()}, err)
		return
	}
	dbChirp, err := cfg.Db.CreateChirp(r.Context(), database.CreateChirpParams{
		Body:   cleanedMsg,
		UserID: req.UserId,
	})
	if err != nil {
		respondWithJSON(
			w,
			http.StatusInternalServerError,
			baseErrorResponse{
				error: "Something went wrong",
			},
			err)
		return
	}
	res := models.Chirp{
		Id:        dbChirp.ID,
		CreatedAt: dbChirp.CreatedAt,
		UpdatedAt: dbChirp.UpdatedAt,
		Body:      dbChirp.Body,
		UserId:    dbChirp.UserID,
	}
	respondWithJSON(w, http.StatusCreated, res, nil)
}

func validateChirp(msg string) (string, error) {
	badWords := []string{"kerfuffle", "sharbert", "fornax"}
	if len(msg) > 140 {
		return "", errors.New("Invalid chirp length. Can not be longer than 140.")
	}
	cleanMsg := obfuscateBadWords(msg, badWords)
	return cleanMsg, nil
}

func obfuscateBadWords(input string, badWords []string) string {
	output := input
	inputSplit := strings.Split(input, " ")
	outputSplit := strings.Split(output, " ")
	for i := range outputSplit {
		for j := range badWords {
			if badWords[j] == strings.ToLower(outputSplit[i]) {
				inputSplit[i] = "****"
			}
		}
	}
	return strings.Join(inputSplit, " ")
}
