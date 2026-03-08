package api

import (
	"fmt"
	"io"
	"net/http"
)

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
