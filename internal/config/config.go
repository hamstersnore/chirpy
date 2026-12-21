package config

import (
	"fmt"
	"log"
	"net/http"
	"sync/atomic"

	"github.com/hamstersnore/chirpy/internal/database"
)

type ApiConfig struct {
	FileserverHits atomic.Int32
	MetricsHandler func(http.ResponseWriter, *http.Request)
	Db             *database.Queries
	Platform       string
	JwtSecret      string
}

func (cfg *ApiConfig) MiddlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		cfg.FileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})

}

func (cfg *ApiConfig) HandlerMetrics(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Header().Add("Content-Type", "text/html")
	body := fmt.Sprintf(`
		<html>
		  	<body>
			    <h1>Welcome, Chirpy Admin</h1>
			    <p>Chirpy has been visited %d times!</p>
			</body>
		</html>`,
		cfg.FileserverHits.Load())
	w.Write([]byte(body))
}

func (cfg *ApiConfig) HandlerReset(w http.ResponseWriter, r *http.Request) {
	if cfg.Platform == "dev" {
		cfg.Db.DeleteAllUsers(r.Context())
		cfg.FileserverHits.Swap(0)
		w.WriteHeader(http.StatusOK)
		return
	}
	w.WriteHeader(http.StatusForbidden)
}
