package middleware

import (
	"net/http"

	"github.com/hamstersnore/chirpy/internal/config"
)

type HandlerWithConfig func(http.ResponseWriter, *http.Request, *config.ApiConfig)

func PassConfigurationMiddleware(next HandlerWithConfig, cfg *config.ApiConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		next(w, r, cfg)
	}
}
