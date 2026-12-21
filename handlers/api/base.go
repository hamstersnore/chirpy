package api

import (
	"encoding/json"
	"log"
	"net/http"
)

type baseErrorResponse struct {
	Error string `json:"error"`
}

func respondWithError(w http.ResponseWriter, code int, msg string) {
	w.WriteHeader(code)
	w.Write([]byte(msg))
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}, err error) {
	if err != nil {
		log.Printf("Error -> %v", err)
	}
	data, err := json.Marshal(payload)
	if err != nil {
		respondWithError(w, 500, "Error encoding response")
		return
	}
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(data)
}
