package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/hamstersnore/chirpy/internal/auth"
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
		respondWithJSON(w, http.StatusBadRequest, baseErrorResponse{Error: "Invalid request"}, err)
		return
	}
	cleanedMsg, err := validateChirp(req.Body)
	if err != nil {
		respondWithJSON(w, http.StatusBadRequest, baseErrorResponse{Error: err.Error()}, err)
		return
	}
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithJSON(w, http.StatusBadRequest, baseErrorResponse{Error: "Token not found"}, err)
	}
	userId, err := auth.ValidateJWT(token, cfg.JwtSecret)
	if err != nil {
		respondWithJSON(w, http.StatusUnauthorized, baseErrorResponse{Error: "Invalid JWT"}, err)
	}
	dbChirp, err := cfg.Db.CreateChirp(r.Context(), database.CreateChirpParams{
		Body:   cleanedMsg,
		UserID: userId,
	})
	if err != nil {
		respondWithJSON(
			w,
			http.StatusInternalServerError,
			baseErrorResponse{
				Error: "Something went wrong",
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
