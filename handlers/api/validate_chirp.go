package api

import (
	"encoding/json"
	"net/http"
	"strings"
)

type validateChirpRequest struct {
	Body string `json:"body"`
}

type validateChirpErrorResponse struct {
	Error string `json:"error"`
}

type validateChirpOkResponse struct {
	CleanedBody string `json:"cleaned_body"`
}

func HandlerValidateChirp(w http.ResponseWriter, r *http.Request) {
	badWords := []string{"kerfuffle", "sharbert", "fornax"}
	decoder := json.NewDecoder(r.Body)
	var req validateChirpRequest
	err := decoder.Decode(&req)
	if err != nil {
		respondWithJSON(w, http.StatusBadRequest, validateChirpErrorResponse{Error: "Error decoding request"})
		return
	}
	if len(req.Body) > 140 {
		respondWithJSON(w, http.StatusBadRequest, validateChirpErrorResponse{Error: "Chirp is too long"})
		return
	}
	cleanMsg := obfuscateBadWords(req.Body, badWords)
	respondWithJSON(w, http.StatusOK, validateChirpOkResponse{CleanedBody: cleanMsg})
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
