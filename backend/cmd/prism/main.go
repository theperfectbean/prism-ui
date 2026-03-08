package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/gary/prism-ui/backend/internal/api"
	"github.com/gary/prism-ui/backend/internal/models"
)

func main() {
	dbPath := getEnv("DB_PATH", "/data/prism.db")
	liteLLMURL := getEnv("LITELLM_URL", "http://localhost:4000")
	liteLLMMasterKey := getEnv("LITELLM_MASTER_KEY", "")
	listenAddr := getEnv("LISTEN_ADDR", ":8080")

	db, err := models.OpenAndMigrate(dbPath)
	if err != nil {
		log.Fatalf("failed to initialize sqlite: %v", err)
	}
	defer closeDB(db)

	router := api.NewRouter(db, liteLLMURL, liteLLMMasterKey)

	server := &http.Server{
		Addr:    listenAddr,
		Handler: router,
	}

	log.Printf("backend listening on %s", listenAddr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}

func closeDB(db *sql.DB) {
	if err := db.Close(); err != nil {
		log.Printf("failed to close db: %v", err)
	}
}
