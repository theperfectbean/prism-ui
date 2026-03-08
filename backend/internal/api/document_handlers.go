package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/gary/prism-ui/backend/internal/rag"
)

type ingestURLRequest struct {
	URL string `json:"url"`
}

func (s *Server) listDocumentsHandler(w http.ResponseWriter, r *http.Request) {
	documents, err := s.ragService.ListDocuments(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to list documents"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"documents": documents})
}

func (s *Server) uploadDocumentHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid multipart payload"})
		return
	}

	file, fileHeader, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "file is required"})
		return
	}
	defer file.Close()

	contentType := fileHeader.Header.Get("Content-Type")
	filename := fileHeader.Filename
	if contentType == "" {
		contentType = detectContentType(filename)
	}

	text, err := rag.ExtractTextFromUpload(file, filename, contentType)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	documentID := generateID("doc")
	chunkCount, err := s.ragService.IngestText(r.Context(), rag.IngestInput{
		DocumentID:  documentID,
		Filename:    filename,
		ContentType: contentType,
		Text:        text,
	})
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": fmt.Sprintf("failed to ingest document: %v", err)})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"id":          documentID,
		"filename":    filename,
		"content_type": contentType,
		"chunk_count": chunkCount,
	})
}

func (s *Server) ingestURLHandler(w http.ResponseWriter, r *http.Request) {
	var payload ingestURLRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON payload"})
		return
	}

	urlValue := strings.TrimSpace(payload.URL)
	if urlValue == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "url is required"})
		return
	}

	text, err := rag.ExtractTextFromURL(urlValue)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("failed to fetch URL: %v", err)})
		return
	}

	documentID := generateID("doc")
	chunkCount, err := s.ragService.IngestText(r.Context(), rag.IngestInput{
		DocumentID:  documentID,
		Filename:    urlValue,
		ContentType: "text/html",
		Text:        text,
	})
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": fmt.Sprintf("failed to ingest URL: %v", err)})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"id":          documentID,
		"filename":    urlValue,
		"content_type": "text/html",
		"chunk_count": chunkCount,
	})
}

func (s *Server) deleteDocumentHandler(w http.ResponseWriter, r *http.Request) {
	documentID := chi.URLParam(r, "id")
	if strings.TrimSpace(documentID) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "document id is required"})
		return
	}

	if err := s.ragService.DeleteDocument(r.Context(), documentID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": fmt.Sprintf("failed to delete document: %v", err)})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func detectContentType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".txt":
		return "text/plain"
	case ".md":
		return "text/markdown"
	case ".html":
		return "text/html"
	case ".pdf":
		return "application/pdf"
	case ".docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	default:
		return "application/octet-stream"
	}
}
