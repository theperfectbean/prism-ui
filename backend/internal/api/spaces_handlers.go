package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

type spaceResponse struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Instructions string `json:"instructions"`
	CreatedAt    string `json:"created_at,omitempty"`
	UpdatedAt    string `json:"updated_at,omitempty"`
}

type spaceDocumentResponse struct {
	ID         string `json:"id"`
	Filename   string `json:"filename"`
	ContentType string `json:"content_type"`
	ChunkCount int    `json:"chunk_count"`
	CreatedAt  string `json:"created_at,omitempty"`
}

type spaceDetailResponse struct {
	Space         spaceResponse             `json:"space"`
	Documents     []spaceDocumentResponse   `json:"documents"`
	Conversations []conversationResponse    `json:"conversations"`
}

type createSpacePayload struct {
	Name         string `json:"name"`
	Instructions string `json:"instructions"`
}

type updateSpacePayload struct {
	Name         string   `json:"name"`
	Instructions string   `json:"instructions"`
	DocumentIDs  []string `json:"document_ids"`
}

type spaceDocumentPayload struct {
	DocumentID string `json:"document_id"`
}

func (s *Server) listSpacesHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.QueryContext(r.Context(), `SELECT id, name, instructions, created_at, updated_at FROM spaces ORDER BY updated_at DESC`)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to list spaces"})
		return
	}
	defer rows.Close()

	spaces := make([]spaceResponse, 0)
	for rows.Next() {
		var item spaceResponse
		if err := rows.Scan(&item.ID, &item.Name, &item.Instructions, &item.CreatedAt, &item.UpdatedAt); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to decode spaces"})
			return
		}
		spaces = append(spaces, item)
	}

	if err := rows.Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to iterate spaces"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"spaces": spaces})
}

func (s *Server) createSpaceHandler(w http.ResponseWriter, r *http.Request) {
	var payload createSpacePayload
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&payload)
	}

	name := strings.TrimSpace(payload.Name)
	if name == "" {
		name = "New Space"
	}

	instructions := strings.TrimSpace(payload.Instructions)
	spaceID := generateID("space")

	_, err := s.db.ExecContext(
		r.Context(),
		`INSERT INTO spaces (id, name, instructions) VALUES (?, ?, ?)`,
		spaceID,
		name,
		instructions,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create space"})
		return
	}

	writeJSON(w, http.StatusCreated, spaceResponse{ID: spaceID, Name: name, Instructions: instructions})
}

func (s *Server) getSpaceHandler(w http.ResponseWriter, r *http.Request) {
	spaceID := chi.URLParam(r, "id")
	if strings.TrimSpace(spaceID) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "space id is required"})
		return
	}

	var space spaceResponse
	err := s.db.QueryRowContext(
		r.Context(),
		`SELECT id, name, instructions, created_at, updated_at FROM spaces WHERE id = ?`,
		spaceID,
	).Scan(&space.ID, &space.Name, &space.Instructions, &space.CreatedAt, &space.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "space not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to fetch space"})
		return
	}

	docRows, err := s.db.QueryContext(
		r.Context(),
		`SELECT d.id, d.filename, d.content_type, d.chunk_count, d.created_at
		 FROM space_documents sd
		 JOIN documents d ON d.id = sd.document_id
		 WHERE sd.space_id = ?
		 ORDER BY d.created_at DESC`,
		spaceID,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to fetch space documents"})
		return
	}
	defer docRows.Close()

	documents := make([]spaceDocumentResponse, 0)
	for docRows.Next() {
		var item spaceDocumentResponse
		if err := docRows.Scan(&item.ID, &item.Filename, &item.ContentType, &item.ChunkCount, &item.CreatedAt); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to decode space documents"})
			return
		}
		documents = append(documents, item)
	}

	convRows, err := s.db.QueryContext(
		r.Context(),
		`SELECT id, title, created_at, updated_at
		 FROM conversations
		 WHERE space_id = ?
		 ORDER BY updated_at DESC`,
		spaceID,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to fetch space conversations"})
		return
	}
	defer convRows.Close()

	conversations := make([]conversationResponse, 0)
	for convRows.Next() {
		var item conversationResponse
		if err := convRows.Scan(&item.ID, &item.Title, &item.CreatedAt, &item.UpdatedAt); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to decode space conversations"})
			return
		}
		conversations = append(conversations, item)
	}

	writeJSON(w, http.StatusOK, spaceDetailResponse{Space: space, Documents: documents, Conversations: conversations})
}

func (s *Server) updateSpaceHandler(w http.ResponseWriter, r *http.Request) {
	spaceID := chi.URLParam(r, "id")
	if strings.TrimSpace(spaceID) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "space id is required"})
		return
	}

	var payload updateSpacePayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
		return
	}

	name := strings.TrimSpace(payload.Name)
	if name == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name is required"})
		return
	}

	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to update space"})
		return
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(
		r.Context(),
		`UPDATE spaces SET name = ?, instructions = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		name,
		strings.TrimSpace(payload.Instructions),
		spaceID,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to update space"})
		return
	}

	affected, err := result.RowsAffected()
	if err != nil || affected == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "space not found"})
		return
	}

	if _, err := tx.ExecContext(r.Context(), `DELETE FROM space_documents WHERE space_id = ?`, spaceID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to update space documents"})
		return
	}

	for _, documentID := range payload.DocumentIDs {
		docID := strings.TrimSpace(documentID)
		if docID == "" {
			continue
		}
		if _, err := tx.ExecContext(r.Context(), `INSERT OR IGNORE INTO space_documents (space_id, document_id) VALUES (?, ?)`, spaceID, docID); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to update space documents"})
			return
		}
	}

	if err := tx.Commit(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to update space"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) deleteSpaceHandler(w http.ResponseWriter, r *http.Request) {
	spaceID := chi.URLParam(r, "id")
	if strings.TrimSpace(spaceID) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "space id is required"})
		return
	}

	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to delete space"})
		return
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(r.Context(), `UPDATE conversations SET space_id = NULL WHERE space_id = ?`, spaceID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to delete space"})
		return
	}

	result, err := tx.ExecContext(r.Context(), `DELETE FROM spaces WHERE id = ?`, spaceID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to delete space"})
		return
	}

	affected, err := result.RowsAffected()
	if err != nil || affected == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "space not found"})
		return
	}

	if err := tx.Commit(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to delete space"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) addSpaceDocumentHandler(w http.ResponseWriter, r *http.Request) {
	spaceID := chi.URLParam(r, "id")
	if strings.TrimSpace(spaceID) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "space id is required"})
		return
	}

	var payload spaceDocumentPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
		return
	}

	documentID := strings.TrimSpace(payload.DocumentID)
	if documentID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "document_id is required"})
		return
	}

	if _, err := s.db.ExecContext(r.Context(), `INSERT OR IGNORE INTO space_documents (space_id, document_id) VALUES (?, ?)`, spaceID, documentID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to attach document"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) removeSpaceDocumentHandler(w http.ResponseWriter, r *http.Request) {
	spaceID := chi.URLParam(r, "id")
	docID := chi.URLParam(r, "docId")
	if strings.TrimSpace(spaceID) == "" || strings.TrimSpace(docID) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "space id and document id are required"})
		return
	}

	if _, err := s.db.ExecContext(r.Context(), `DELETE FROM space_documents WHERE space_id = ? AND document_id = ?`, spaceID, docID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to detach document"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
