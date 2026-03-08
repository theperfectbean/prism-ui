package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

type rolePayload struct {
	Name         string   `json:"name"`
	Rules        string   `json:"rules"`
	DefaultFiles []string `json:"default_files"`
}

type roleResponse struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Rules        string   `json:"rules"`
	DefaultFiles []string `json:"default_files"`
	CreatedAt    string   `json:"created_at,omitempty"`
	UpdatedAt    string   `json:"updated_at,omitempty"`
}

func (s *Server) listRolesHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.QueryContext(
		r.Context(),
		`SELECT id, name, rules, default_files, created_at, updated_at FROM roles ORDER BY updated_at DESC`,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to list roles"})
		return
	}
	defer rows.Close()

	roles := make([]roleResponse, 0)
	for rows.Next() {
		var role roleResponse
		var defaultFilesRaw string
		if err := rows.Scan(&role.ID, &role.Name, &role.Rules, &defaultFilesRaw, &role.CreatedAt, &role.UpdatedAt); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to decode roles"})
			return
		}
		role.DefaultFiles = parseDefaultFiles(defaultFilesRaw)
		roles = append(roles, role)
	}

	writeJSON(w, http.StatusOK, map[string]any{"roles": roles})
}

func (s *Server) createRoleHandler(w http.ResponseWriter, r *http.Request) {
	var payload rolePayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON payload"})
		return
	}

	name := strings.TrimSpace(payload.Name)
	if name == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name is required"})
		return
	}

	defaultFilesJSON, err := json.Marshal(payload.DefaultFiles)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid default_files"})
		return
	}

	id := generateID("role")
	_, err = s.db.ExecContext(
		r.Context(),
		`INSERT INTO roles (id, name, rules, default_files) VALUES (?, ?, ?, ?)`,
		id,
		name,
		strings.TrimSpace(payload.Rules),
		string(defaultFilesJSON),
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create role"})
		return
	}

	writeJSON(w, http.StatusCreated, roleResponse{
		ID:           id,
		Name:         name,
		Rules:        strings.TrimSpace(payload.Rules),
		DefaultFiles: payload.DefaultFiles,
	})
}

func (s *Server) updateRoleHandler(w http.ResponseWriter, r *http.Request) {
	roleID := chi.URLParam(r, "id")
	if strings.TrimSpace(roleID) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "role id is required"})
		return
	}

	var payload rolePayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON payload"})
		return
	}

	name := strings.TrimSpace(payload.Name)
	if name == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name is required"})
		return
	}

	defaultFilesJSON, err := json.Marshal(payload.DefaultFiles)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid default_files"})
		return
	}

	result, err := s.db.ExecContext(
		r.Context(),
		`UPDATE roles SET name = ?, rules = ?, default_files = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		name,
		strings.TrimSpace(payload.Rules),
		string(defaultFilesJSON),
		roleID,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to update role"})
		return
	}

	affected, err := result.RowsAffected()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to update role"})
		return
	}
	if affected == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "role not found"})
		return
	}

	writeJSON(w, http.StatusOK, roleResponse{
		ID:           roleID,
		Name:         name,
		Rules:        strings.TrimSpace(payload.Rules),
		DefaultFiles: payload.DefaultFiles,
	})
}

func (s *Server) deleteRoleHandler(w http.ResponseWriter, r *http.Request) {
	roleID := chi.URLParam(r, "id")
	if strings.TrimSpace(roleID) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "role id is required"})
		return
	}

	result, err := s.db.ExecContext(r.Context(), `DELETE FROM roles WHERE id = ?`, roleID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to delete role"})
		return
	}

	affected, err := result.RowsAffected()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to delete role"})
		return
	}
	if affected == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "role not found"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func parseDefaultFiles(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}

	var parsed []string
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return []string{}
	}
	return parsed
}

func formatRoleError(action string, err error) string {
	return fmt.Sprintf("failed to %s role: %v", action, err)
}
