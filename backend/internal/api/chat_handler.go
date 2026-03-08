package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gary/prism-ui/backend/internal/gateway"
	"github.com/gary/prism-ui/backend/internal/rag"
)

type chatStreamRequest struct {
	ConversationID string            `json:"conversation_id"`
	Models         []string          `json:"models"`
	Messages       []gateway.Message `json:"messages"`
	RoleID         string            `json:"role_id"`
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

	if len(payload.Models) == 0 || len(payload.Models) > 3 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "models must include between 1 and 3 entries"})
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

	if err := s.ensureConversation(r.Context(), conversationID, payload.Messages); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to initialize conversation"})
		return
	}

	finalMessages := append([]gateway.Message{}, payload.Messages...)
	var roleDefaultFiles []string
	if payload.RoleID != "" {
		roleRules, defaultFiles, err := s.loadRoleContext(r.Context(), payload.RoleID)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid role_id"})
			return
		}
		roleDefaultFiles = defaultFiles
		if roleRules != "" {
			finalMessages = append([]gateway.Message{{Role: "system", Content: roleRules}}, finalMessages...)
		}
	}

	if s.ragService != nil {
		queryText := latestUserMessage(payload.Messages)
		retrievedChunks, err := s.ragService.SearchChunks(r.Context(), queryText, 5)
		if err == nil && len(roleDefaultFiles) > 0 {
			defaultFileChunks, defaultErr := s.ragService.FetchChunksForDocuments(r.Context(), roleDefaultFiles, 2)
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

	eventCh := make(chan sseEvent, 256)
	outputs := make([]string, len(payload.Models))
	var outputsMu sync.Mutex
	var wg sync.WaitGroup

	eventCh <- sseEvent{Column: 0, Model: payload.Models[0], ConversationID: conversationID}

	for index, modelName := range payload.Models {
		wg.Add(1)
		go func(column int, model string) {
			defer wg.Done()
			s.streamModel(r.Context(), finalMessages, model, column, eventCh, &outputsMu, outputs)
		}(index, modelName)
	}

	go func() {
		wg.Wait()
		close(eventCh)
	}()

	for event := range eventCh {
		if err := s.writeSSE(w, event); err != nil {
			return
		}
		flusher.Flush()
	}

	if err := s.persistTurn(r.Context(), conversationID, payload.Messages, payload.Models, outputs); err != nil {
		fmt.Printf("warning: persist failed: %v\n", err)
	}
}

func (s *Server) streamModel(
	ctx context.Context,
	messages []gateway.Message,
	model string,
	column int,
	eventCh chan<- sseEvent,
	outputsMu *sync.Mutex,
	outputs []string,
) {
	body, status, err := s.gatewayClient.StartChatStream(ctx, gateway.ChatRequest{
		Model:    model,
		Messages: messages,
		Stream:   true,
	})
	if err != nil {
		eventCh <- sseEvent{Column: column, Model: model, Error: err.Error(), Done: true}
		return
	}
	defer body.Close()

	if status >= http.StatusBadRequest {
		errorBody, _ := io.ReadAll(io.LimitReader(body, 4096))
		eventCh <- sseEvent{Column: column, Model: model, Error: fmt.Sprintf("upstream status %d: %s", status, strings.TrimSpace(string(errorBody))), Done: true}
		return
	}

	doneSent := false
	parseErr := gateway.ParseChatCompletionStream(body, func(chunk gateway.StreamChunk) error {
		if chunk.Done && doneSent {
			return nil
		}
		if chunk.Token != "" {
			outputsMu.Lock()
			outputs[column] += chunk.Token
			outputsMu.Unlock()
			eventCh <- sseEvent{Column: column, Model: model, Token: chunk.Token}
		}
		if chunk.Done {
			doneSent = true
			eventCh <- sseEvent{Column: column, Model: model, Done: true}
		}
		return nil
	})
	if parseErr != nil {
		eventCh <- sseEvent{Column: column, Model: model, Error: parseErr.Error(), Done: true}
	}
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

func (s *Server) ensureConversation(ctx context.Context, conversationID string, messages []gateway.Message) error {
	title := "New Chat"
	for _, message := range messages {
		if message.Role == "user" && strings.TrimSpace(message.Content) != "" {
			title = truncateString(strings.TrimSpace(message.Content), 60)
			break
		}
	}

	_, err := s.db.ExecContext(
		ctx,
		`INSERT OR IGNORE INTO conversations (id, title) VALUES (?, ?)`,
		conversationID,
		title,
	)
	if err != nil {
		return err
	}

	_, err = s.db.ExecContext(
		ctx,
		`UPDATE conversations SET updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		conversationID,
	)
	return err
}

func (s *Server) loadRoleContext(ctx context.Context, roleID string) (string, []string, error) {
	var rules string
	var defaultFilesRaw string
	err := s.db.QueryRowContext(ctx, `SELECT rules, default_files FROM roles WHERE id = ?`, roleID).Scan(&rules, &defaultFilesRaw)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", nil, fmt.Errorf("role not found")
		}
		return "", nil, err
	}

	defaultFiles := make([]string, 0)
	if strings.TrimSpace(defaultFilesRaw) != "" {
		_ = json.Unmarshal([]byte(defaultFilesRaw), &defaultFiles)
	}
	return rules, defaultFiles, nil
}

func (s *Server) persistTurn(ctx context.Context, conversationID string, messages []gateway.Message, models []string, outputs []string) error {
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

	for index, output := range outputs {
		if strings.TrimSpace(output) == "" {
			continue
		}
		if _, err := s.db.ExecContext(
			ctx,
			`INSERT INTO messages (id, conversation_id, column_index, role, content, model) VALUES (?, ?, ?, ?, ?, ?)`,
			generateID("msg"),
			conversationID,
			index,
			"assistant",
			output,
			models[index],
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
