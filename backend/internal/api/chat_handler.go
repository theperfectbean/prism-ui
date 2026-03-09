package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/gary/prism-ui/backend/internal/gateway"
	"github.com/gary/prism-ui/backend/internal/rag"
)

type chatStreamRequest struct {
	ConversationID string            `json:"conversation_id"`
	Model          string            `json:"model"`
	Messages       []gateway.Message `json:"messages"`
	SpaceID        string            `json:"space_id"`
}

type sseEvent struct {
	Column         int    `json:"column"`
	Model          string `json:"model"`
	Token          string `json:"token,omitempty"`
	Done           bool   `json:"done,omitempty"`
	Error          string `json:"error,omitempty"`
	ConversationID string `json:"conversation_id,omitempty"`
}

func (s *Server) chatStreamHandler(w http.ResponseWriter, r *http.Request) {
	var payload chatStreamRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON payload"})
		return
	}

	model := strings.TrimSpace(payload.Model)
	if model == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "model is required"})
		return
	}
	if len(payload.Messages) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "messages are required"})
		return
	}

	conversationID := strings.TrimSpace(payload.ConversationID)
	if conversationID == "" {
		conversationID = generateID("conv")
	}

	if err := s.ensureConversation(r.Context(), conversationID, strings.TrimSpace(payload.SpaceID), payload.Messages); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to initialize conversation"})
		return
	}

	finalMessages := append([]gateway.Message{}, payload.Messages...)
	var spaceDocumentIDs []string
	if strings.TrimSpace(payload.SpaceID) != "" {
		spaceRules, documentIDs, err := s.loadSpaceContext(r.Context(), payload.SpaceID)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid space_id"})
			return
		}
		spaceDocumentIDs = documentIDs
		if spaceRules != "" {
			finalMessages = append([]gateway.Message{{Role: "system", Content: spaceRules}}, finalMessages...)
		}
	}

	if s.ragService != nil {
		queryText := latestUserMessage(payload.Messages)
		retrievedChunks, err := s.ragService.SearchChunks(r.Context(), queryText, 5)
		if err == nil && len(spaceDocumentIDs) > 0 {
			defaultFileChunks, defaultErr := s.ragService.FetchChunksForDocuments(r.Context(), spaceDocumentIDs, 2)
			if defaultErr == nil {
				retrievedChunks = append(retrievedChunks, defaultFileChunks...)
			}
		}
		contextBlock := rag.BuildContextBlock(retrievedChunks)
		if contextBlock != "" {
			finalMessages = prependSystemContext(finalMessages, contextBlock)
		}
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "streaming not supported"})
		return
	}

	if err := s.writeSSE(w, sseEvent{Column: 0, Model: model, ConversationID: conversationID}); err != nil {
		return
	}
	flusher.Flush()

	output, err := s.streamModel(r.Context(), finalMessages, model, w, flusher)
	if err != nil {
		_ = s.writeSSE(w, sseEvent{Column: 0, Model: model, Error: err.Error(), Done: true})
		flusher.Flush()
	}

	if err := s.persistTurn(r.Context(), conversationID, payload.Messages, model, output); err != nil {
		fmt.Printf("warning: persist failed: %v\n", err)
	}
}

func (s *Server) streamModel(
	ctx context.Context,
	messages []gateway.Message,
	model string,
	w http.ResponseWriter,
	flusher http.Flusher,
) (string, error) {
	body, status, err := s.gatewayClient.StartChatStream(ctx, gateway.ChatRequest{
		Model:    model,
		Messages: messages,
		Stream:   true,
	})
	if err != nil {
		return "", err
	}
	defer body.Close()

	if status >= http.StatusBadRequest {
		errorBody, _ := io.ReadAll(io.LimitReader(body, 4096))
		return "", fmt.Errorf("upstream status %d: %s", status, strings.TrimSpace(string(errorBody)))
	}

	doneSent := false
	var output strings.Builder
	parseErr := gateway.ParseChatCompletionStream(body, func(chunk gateway.StreamChunk) error {
		if chunk.Done && doneSent {
			return nil
		}
		if chunk.Token != "" {
			output.WriteString(chunk.Token)
			if err := s.writeSSE(w, sseEvent{Column: 0, Model: model, Token: chunk.Token}); err != nil {
				return err
			}
			flusher.Flush()
		}
		if chunk.Done {
			doneSent = true
			if err := s.writeSSE(w, sseEvent{Column: 0, Model: model, Done: true}); err != nil {
				return err
			}
			flusher.Flush()
		}
		return nil
	})
	if parseErr != nil {
		return output.String(), parseErr
	}

	return output.String(), nil
}

func (s *Server) writeSSE(w http.ResponseWriter, event sseEvent) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}

	if _, err := fmt.Fprintf(w, "data: %s\n\n", payload); err != nil {
		return err
	}

	return nil
}

func (s *Server) ensureConversation(ctx context.Context, conversationID string, spaceID string, messages []gateway.Message) error {
	title := "New Chat"
	for _, message := range messages {
		if message.Role == "user" && strings.TrimSpace(message.Content) != "" {
			title = truncateString(strings.TrimSpace(message.Content), 60)
			break
		}
	}

	_, err := s.db.ExecContext(
		ctx,
		`INSERT OR IGNORE INTO conversations (id, title, space_id) VALUES (?, ?, NULLIF(?, ''))`,
		conversationID,
		title,
		spaceID,
	)
	if err != nil {
		return err
	}

	if strings.TrimSpace(spaceID) != "" {
		if _, err := s.db.ExecContext(ctx, `UPDATE conversations SET space_id = NULLIF(?, '') WHERE id = ?`, spaceID, conversationID); err != nil {
			return err
		}
	}

	_, err = s.db.ExecContext(
		ctx,
		`UPDATE conversations SET updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		conversationID,
	)
	return err
}

func (s *Server) loadSpaceContext(ctx context.Context, spaceID string) (string, []string, error) {
	var instructions string
	err := s.db.QueryRowContext(ctx, `SELECT instructions FROM spaces WHERE id = ?`, spaceID).Scan(&instructions)
	if err != nil {
		return "", nil, err
	}

	rows, err := s.db.QueryContext(ctx, `SELECT document_id FROM space_documents WHERE space_id = ?`, spaceID)
	if err != nil {
		return "", nil, err
	}
	defer rows.Close()

	documentIDs := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return "", nil, err
		}
		documentIDs = append(documentIDs, id)
	}

	if err := rows.Err(); err != nil {
		return "", nil, err
	}

	return instructions, documentIDs, nil
}

func (s *Server) persistTurn(ctx context.Context, conversationID string, messages []gateway.Message, model string, output string) error {
	latestUser := ""
	for idx := len(messages) - 1; idx >= 0; idx-- {
		if messages[idx].Role == "user" {
			latestUser = messages[idx].Content
			break
		}
	}

	if strings.TrimSpace(latestUser) != "" {
		if _, err := s.db.ExecContext(
			ctx,
			`INSERT INTO messages (id, conversation_id, column_index, role, content, model) VALUES (?, ?, ?, ?, ?, ?)`,
			generateID("msg"),
			conversationID,
			0,
			"user",
			latestUser,
			nil,
		); err != nil {
			return err
		}
	}

	if strings.TrimSpace(output) != "" {
		if _, err := s.db.ExecContext(
			ctx,
			`INSERT INTO messages (id, conversation_id, column_index, role, content, model) VALUES (?, ?, ?, ?, ?, ?)`,
			generateID("msg"),
			conversationID,
			0,
			"assistant",
			output,
			model,
		); err != nil {
			return err
		}
	}

	_, err := s.db.ExecContext(
		ctx,
		`UPDATE conversations SET updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		conversationID,
	)
	return err
}

func generateID(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
}

func truncateString(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max]
}

func latestUserMessage(messages []gateway.Message) string {
	for idx := len(messages) - 1; idx >= 0; idx-- {
		if messages[idx].Role == "user" {
			return strings.TrimSpace(messages[idx].Content)
		}
	}
	return ""
}

func prependSystemContext(messages []gateway.Message, contextBlock string) []gateway.Message {
	systemMessages := make([]gateway.Message, 0)
	nonSystemMessages := make([]gateway.Message, 0)
	for _, message := range messages {
		if message.Role == "system" {
			systemMessages = append(systemMessages, message)
			continue
		}
		nonSystemMessages = append(nonSystemMessages, message)
	}

	sort.SliceStable(systemMessages, func(i, j int) bool {
		return i < j
	})

	systemMessages = append(systemMessages, gateway.Message{Role: "system", Content: contextBlock})
	return append(systemMessages, nonSystemMessages...)
}
