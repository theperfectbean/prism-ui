package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gary/prism-ui/backend/internal/gateway"
	"github.com/gary/prism-ui/backend/internal/rag"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

type Server struct {
	db         *sql.DB
	liteLLMURL string
	liteLLMMasterKey string
	httpClient *http.Client
	gatewayClient *gateway.Client
	ragService *rag.Service
}

func NewRouter(db *sql.DB, liteLLMURL string, liteLLMMasterKey string, ragService *rag.Service) http.Handler {
	defaultHTTPClient := &http.Client{Timeout: 20 * time.Second}
	s := &Server{
		db:         db,
		liteLLMURL: liteLLMURL,
		liteLLMMasterKey: liteLLMMasterKey,
		httpClient: defaultHTTPClient,
		gatewayClient: gateway.NewClient(liteLLMURL, liteLLMMasterKey, &http.Client{}),
		ragService: ragService,
	}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/api/health", s.healthHandler)
	r.Get("/api/models", s.modelsHandler)
	r.Get("/api/models/curated", s.curatedModelsHandler)

	r.Route("/api/conversations", func(r chi.Router) {
		r.Get("/", s.listConversationsHandler)
		r.Post("/", s.createConversationHandler)
		r.Get("/{id}", s.getConversationHandler)
		r.Delete("/{id}", s.deleteConversationHandler)
	})

	r.Post("/api/chat/stream", s.chatStreamHandler)

	r.Route("/api/spaces", func(r chi.Router) {
		r.Get("/", s.listSpacesHandler)
		r.Post("/", s.createSpaceHandler)
		r.Get("/{id}", s.getSpaceHandler)
		r.Put("/{id}", s.updateSpaceHandler)
		r.Delete("/{id}", s.deleteSpaceHandler)
		r.Post("/{id}/documents", s.addSpaceDocumentHandler)
		r.Delete("/{id}/documents/{docId}", s.removeSpaceDocumentHandler)
	})

	r.Route("/api/documents", func(r chi.Router) {
		r.Get("/", s.listDocumentsHandler)
		r.Post("/upload", s.uploadDocumentHandler)
		r.Post("/url", s.ingestURLHandler)
		r.Delete("/{id}", s.deleteDocumentHandler)
	})

	return r
}

func (s *Server) healthHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
