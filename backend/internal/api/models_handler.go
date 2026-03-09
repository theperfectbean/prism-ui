package api

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

func (s *Server) curatedModelsHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.QueryContext(r.Context(), "SELECT id, display_name, provider, tier FROM active_models ORDER BY tier, display_name")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to query models"})
		return
	}
	defer rows.Close()

	type curatedModel struct {
		ID          string `json:"id"`
		DisplayName string `json:"display_name"`
		Provider    string `json:"provider"`
		Tier        string `json:"tier"`
	}

	var models []curatedModel
	for rows.Next() {
		var m curatedModel
		if err := rows.Scan(&m.ID, &m.DisplayName, &m.Provider, &m.Tier); err != nil {
			log.Printf("failed to scan active_models: %v", err)
			continue
		}
		models = append(models, m)
	}
	if err := rows.Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "error iterating models"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"data": models})
}

func (s *Server) modelsHandler(w http.ResponseWriter, r *http.Request) {
	request, err := http.NewRequestWithContext(r.Context(), http.MethodGet, fmt.Sprintf("%s/models", s.liteLLMURL), nil)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create request"})
		return
	}
	if s.liteLLMMasterKey != "" {
		request.Header.Set("Authorization", fmt.Sprintf("Bearer %s", s.liteLLMMasterKey))
	}

	response, err := s.httpClient.Do(request)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "failed to reach LiteLLM"})
		return
	}
	defer response.Body.Close()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(response.StatusCode)
	_, _ = io.Copy(w, response.Body)
}

func (s *Server) notImplemented(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusNotImplemented, map[string]string{
			"error":   "not_implemented",
			"message": fmt.Sprintf("%s is planned for a later phase", name),
		})
	}
}
