package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/hamstersnore/chirpy/handlers"
	"github.com/hamstersnore/chirpy/handlers/api"
	"github.com/hamstersnore/chirpy/internal/config"
	"github.com/hamstersnore/chirpy/internal/database"
	"github.com/hamstersnore/chirpy/internal/middleware"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file -> %v", err)
	}
	connString := os.Getenv("DB_URL")
	if connString == "" {
		log.Fatal("Connection string not set")
	}
	db, err := sql.Open("postgres", connString)
	if err != nil {
		log.Fatalf("Error opening database: %v", err)
	}

	apiCfg := &config.ApiConfig{
		Db:        database.New(db),
		Platform:  os.Getenv("PLATFORM"),
		JwtSecret: os.Getenv("JWT_SECRET"),
	}
	apiCfg.Db = database.New(db)

	const port = "8080"

	mux := http.NewServeMux()
	mux.Handle("/app/", apiCfg.MiddlewareMetricsInc(http.StripPrefix("/app/", http.FileServer(http.Dir(".")))))
	mux.HandleFunc("GET /api/healthz", handlers.HandlerHealthz)
	mux.HandleFunc("GET /admin/metrics", apiCfg.HandlerMetrics)
	mux.HandleFunc("POST /admin/reset", apiCfg.HandlerReset)
	mux.HandleFunc("POST /api/users", middleware.PassConfigurationMiddleware(api.HandlerCreateUser, apiCfg))
	mux.HandleFunc("POST /api/chirps", middleware.PassConfigurationMiddleware(api.HandlerCreateChirp, apiCfg))
	mux.HandleFunc("GET /api/chirps", middleware.PassConfigurationMiddleware(api.HandlerGetAllChirps, apiCfg))
	mux.HandleFunc("GET /api/chirps/{chirpId}", middleware.PassConfigurationMiddleware(api.HandlerGetChirp, apiCfg))
	mux.HandleFunc("POST /api/login", middleware.PassConfigurationMiddleware(api.HandlerLogin, apiCfg))
	mux.HandleFunc("POST /api/refresh", middleware.PassConfigurationMiddleware(api.HandlerRefresh, apiCfg))
	mux.HandleFunc("POST /api/revoke", middleware.PassConfigurationMiddleware(api.HandlerRevoke, apiCfg))

	server := &http.Server{
		Handler: mux,
		Addr:    ":" + port,
	}

	log.Printf("Serving on port: %s\n", port)
	log.Fatal(server.ListenAndServe())
}
