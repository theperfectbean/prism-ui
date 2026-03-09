package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

type conversationResponse struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	SpaceID   string `json:"space_id,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

type conversationMessageResponse struct {
	ID             string `json:"id"`
	ConversationID string `json:"conversation_id"`
	ColumnIndex    int    `json:"column_index"`
	Role           string `json:"role"`
	Content        string `json:"content"`
	Model          string `json:"model,omitempty"`
	CreatedAt      string `json:"created_at,omitempty"`
}

type conversationDetailResponse struct {
	Conversation conversationResponse          `json:"conversation"`
	Messages     []conversationMessageResponse `json:"messages"`
}

type createConversationPayload struct {
	Title   string `json:"title"`
	SpaceID string `json:"space_id"`
}

func (s *Server) listConversationsHandler(w http.ResponseWriter, r *http.Request) {
	spaceID := strings.TrimSpace(r.URL.Query().Get("space_id"))
	query := `SELECT id, title, COALESCE(space_id, ''), created_at, updated_at FROM conversations`
	args := make([]any, 0)
	if spaceID != "" {
		query += ` WHERE space_id = ?`
		args = append(args, spaceID)
	}
	query += ` ORDER BY updated_at DESC`

	rows, err := s.db.QueryContext(r.Context(), query, args...)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to list conversations"})
		return
	}
	defer rows.Close()

	conversations := make([]conversationResponse, 0)
	for rows.Next() {
		var item conversationResponse
		if err := rows.Scan(&item.ID, &item.Title, &item.SpaceID, &item.CreatedAt, &item.UpdatedAt); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to decode conversations"})
			return
		}
		conversations = append(conversations, item)
	}

	writeJSON(w, http.StatusOK, map[string]any{"conversations": conversations})
}

func (s *Server) createConversationHandler(w http.ResponseWriter, r *http.Request) {
	var payload createConversationPayload
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&payload)
	}

	title := strings.TrimSpace(payload.Title)
	if title == "" {
		title = "New Chat"
	}
	spaceID := strings.TrimSpace(payload.SpaceID)

	conversationID := generateID("conv")
	_, err := s.db.ExecContext(
		r.Context(),
		`INSERT INTO conversations (id, title, space_id) VALUES (?, ?, NULLIF(?, ''))`,
		conversationID,
		title,
		spaceID,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create conversation"})
		return
	}

	writeJSON(w, http.StatusCreated, conversationResponse{
		ID:    conversationID,
		Title: title,
		SpaceID: spaceID,
	})
}

func (s *Server) getConversationHandler(w http.ResponseWriter, r *http.Request) {
	conversationID := chi.URLParam(r, "id")
	if strings.TrimSpace(conversationID) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "conversation id is required"})
		return
	}

	var convo conversationResponse
	err := s.db.QueryRowContext(
		r.Context(),
		`SELECT id, title, COALESCE(space_id, ''), created_at, updated_at FROM conversations WHERE id = ?`,
		conversationID,
	).Scan(&convo.ID, &convo.Title, &convo.SpaceID, &convo.CreatedAt, &convo.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "conversation not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to fetch conversation"})
		return
	}

	rows, err := s.db.QueryContext(
		r.Context(),
		`SELECT id, conversation_id, column_index, role, content, COALESCE(model, ''), created_at
		 FROM messages
		 WHERE conversation_id = ?
		 ORDER BY created_at ASC`,
		conversationID,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to fetch messages"})
		return
	}
	defer rows.Close()

	messages := make([]conversationMessageResponse, 0)
	for rows.Next() {
		var item conversationMessageResponse
		if err := rows.Scan(&item.ID, &item.ConversationID, &item.ColumnIndex, &item.Role, &item.Content, &item.Model, &item.CreatedAt); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to decode messages"})
			return
		}
		messages = append(messages, item)
	}

	writeJSON(w, http.StatusOK, conversationDetailResponse{Conversation: convo, Messages: messages})
}

func (s *Server) deleteConversationHandler(w http.ResponseWriter, r *http.Request) {
	conversationID := chi.URLParam(r, "id")
	if strings.TrimSpace(conversationID) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "conversation id is required"})
		return
	}

	result, err := s.db.ExecContext(r.Context(), `DELETE FROM conversations WHERE id = ?`, conversationID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to delete conversation"})
		return
	}

	affected, err := result.RowsAffected()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to delete conversation"})
		return
	}
	if affected == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "conversation not found"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
