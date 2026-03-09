package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/gary/prism-ui/backend/internal/api"
	"github.com/gary/prism-ui/backend/internal/models"
	"github.com/gary/prism-ui/backend/internal/rag"
	"github.com/gary/prism-ui/backend/internal/worker"
)

func main() {
	dbPath := getEnv("DB_PATH", "/data/prism.db")
	liteLLMURL := getEnv("LITELLM_URL", "http://localhost:4000")
	liteLLMMasterKey := getEnv("LITELLM_MASTER_KEY", "")
	qdrantHost := getEnv("QDRANT_HOST", "localhost")
	qdrantPort := getEnv("QDRANT_PORT", "6334")
	qdrantCollection := getEnv("QDRANT_COLLECTION", "prism_docs")
	embeddingModel := getEnv("EMBEDDING_MODEL", "text-embedding-3-small")
	listenAddr := getEnv("LISTEN_ADDR", ":8080")

	qdrantPortNum, err := strconv.Atoi(qdrantPort)
	if err != nil {
		log.Fatalf("invalid QDRANT_PORT: %v", err)
	}

	db, err := models.OpenAndMigrate(dbPath)
	if err != nil {
		log.Fatalf("failed to initialize sqlite: %v", err)
	}
	defer closeDB(db)

	worker.StartOpenRouterWorker(context.Background(), db)

	ragService, err := rag.NewService(context.Background(), rag.Config{
		QdrantHost:      qdrantHost,
		QdrantPort:      qdrantPortNum,
		CollectionName:  qdrantCollection,
		EmbeddingModel:  embeddingModel,
		LiteLLMURL:      liteLLMURL,
		LiteLLMMasterKey: liteLLMMasterKey,
		DB:              db,
	})
	if err != nil {
		log.Fatalf("failed to initialize rag service: %v", err)
	}

	router := api.NewRouter(db, liteLLMURL, liteLLMMasterKey, ragService)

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
