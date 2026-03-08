package rag

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/gary/prism-ui/backend/internal/gateway"
	"github.com/qdrant/go-client/qdrant"
)

type Config struct {
	QdrantHost       string
	QdrantPort       int
	CollectionName   string
	EmbeddingModel   string
	LiteLLMURL       string
	LiteLLMMasterKey string
	DB               *sql.DB
}

type Service struct {
	collectionName string
	embeddingModel string
	db             *sql.DB
	gatewayClient  *gateway.Client
	qdrantClient   *qdrant.Client
}

type RetrievedChunk struct {
	DocumentID string
	Filename   string
	Text       string
	Score      float32
}

type IngestInput struct {
	DocumentID  string
	Filename    string
	ContentType string
	Text        string
}

func NewService(ctx context.Context, cfg Config) (*Service, error) {
	client, err := qdrant.NewClient(&qdrant.Config{
		Host: cfg.QdrantHost,
		Port: cfg.QdrantPort,
	})
	if err != nil {
		return nil, fmt.Errorf("create qdrant client: %w", err)
	}

	s := &Service{
		collectionName: cfg.CollectionName,
		embeddingModel: cfg.EmbeddingModel,
		db:             cfg.DB,
		gatewayClient:  gateway.NewClient(cfg.LiteLLMURL, cfg.LiteLLMMasterKey, &http.Client{}),
		qdrantClient:   client,
	}

	if err := s.ensureCollection(ctx); err != nil {
		return nil, err
	}

	return s, nil
}

func (s *Service) ensureCollection(ctx context.Context) error {
	exists, err := s.qdrantClient.CollectionExists(ctx, s.collectionName)
	if err != nil {
		return fmt.Errorf("check collection existence: %w", err)
	}
	if exists {
		return nil
	}

	err = s.qdrantClient.CreateCollection(ctx, &qdrant.CreateCollection{
		CollectionName: s.collectionName,
		VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
			Size:     1536,
			Distance: qdrant.Distance_Cosine,
		}),
	})
	if err != nil {
		return fmt.Errorf("create collection: %w", err)
	}

	return nil
}

func (s *Service) IngestText(ctx context.Context, input IngestInput) (int, error) {
	chunks := chunkText(input.Text, 350, 40)
	if len(chunks) == 0 {
		return 0, fmt.Errorf("document has no extractable text")
	}

	vectors, err := s.gatewayClient.CreateEmbeddings(ctx, gateway.EmbeddingRequest{
		Model: s.embeddingModel,
		Input: chunks,
	})
	if err != nil {
		return 0, err
	}
	if len(vectors) != len(chunks) {
		return 0, fmt.Errorf("embedding count mismatch: got %d vectors for %d chunks", len(vectors), len(chunks))
	}

	points := make([]*qdrant.PointStruct, 0, len(chunks))
	for index, chunk := range chunks {
		chunkID := fmt.Sprintf("%s-%d", input.DocumentID, index)
		points = append(points, &qdrant.PointStruct{
			Id:      qdrant.NewID(chunkID),
			Vectors: qdrant.NewVectors(vectors[index]...),
			Payload: qdrant.NewValueMap(map[string]any{
				"document_id": input.DocumentID,
				"filename":    input.Filename,
				"chunk_index": index,
				"text":        chunk,
			}),
		})
	}

	_, err = s.qdrantClient.Upsert(ctx, &qdrant.UpsertPoints{
		CollectionName: s.collectionName,
		Points:         points,
		Wait:           qdrant.PtrOf(true),
	})
	if err != nil {
		return 0, fmt.Errorf("upsert points: %w", err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(
		ctx,
		`INSERT INTO documents (id, filename, content_type, chunk_count) VALUES (?, ?, ?, ?)`,
		input.DocumentID,
		input.Filename,
		input.ContentType,
		len(chunks),
	); err != nil {
		return 0, err
	}

	for index, chunk := range chunks {
		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO document_chunks (id, document_id, chunk_index, content) VALUES (?, ?, ?, ?)`,
			fmt.Sprintf("chunk-%s-%d", input.DocumentID, index),
			input.DocumentID,
			index,
			chunk,
		); err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return len(chunks), nil
}

func (s *Service) SearchChunks(ctx context.Context, query string, limit uint64) ([]RetrievedChunk, error) {
	if strings.TrimSpace(query) == "" {
		return nil, nil
	}

	vectors, err := s.gatewayClient.CreateEmbeddings(ctx, gateway.EmbeddingRequest{
		Model: s.embeddingModel,
		Input: []string{query},
	})
	if err != nil {
		return nil, err
	}
	if len(vectors) == 0 {
		return nil, nil
	}

	result, err := s.qdrantClient.Query(ctx, &qdrant.QueryPoints{
		CollectionName: s.collectionName,
		Query:          qdrant.NewQuery(vectors[0]...),
		Limit:          qdrant.PtrOf(limit),
		WithPayload:    qdrant.NewWithPayload(true),
	})
	if err != nil {
		return nil, fmt.Errorf("query qdrant: %w", err)
	}

	chunks := make([]RetrievedChunk, 0, len(result))
	for _, point := range result {
		documentID, _ := payloadString(point.Payload, "document_id")
		filename, _ := payloadString(point.Payload, "filename")
		text, _ := payloadString(point.Payload, "text")
		chunks = append(chunks, RetrievedChunk{
			DocumentID: documentID,
			Filename:   filename,
			Text:       text,
			Score:      point.Score,
		})
	}

	return chunks, nil
}

func (s *Service) FetchChunksForDocuments(ctx context.Context, documentIDs []string, maxPerDoc int) ([]RetrievedChunk, error) {
	if len(documentIDs) == 0 {
		return nil, nil
	}

	results := make([]RetrievedChunk, 0)
	for _, documentID := range documentIDs {
		rows, err := s.db.QueryContext(
			ctx,
			`SELECT d.filename, dc.content FROM document_chunks dc JOIN documents d ON d.id = dc.document_id WHERE dc.document_id = ? ORDER BY dc.chunk_index LIMIT ?`,
			documentID,
			maxPerDoc,
		)
		if err != nil {
			return nil, err
		}

		for rows.Next() {
			var filename string
			var content string
			if err := rows.Scan(&filename, &content); err != nil {
				rows.Close()
				return nil, err
			}
			results = append(results, RetrievedChunk{DocumentID: documentID, Filename: filename, Text: content})
		}
		rows.Close()
	}

	return results, nil
}

func (s *Service) DeleteDocument(ctx context.Context, documentID string) error {
	filter := &qdrant.Filter{
		Must: []*qdrant.Condition{qdrant.NewMatch("document_id", documentID)},
	}

	_, err := s.qdrantClient.Delete(ctx, &qdrant.DeletePoints{
		CollectionName: s.collectionName,
		Points: &qdrant.PointsSelector{
			PointsSelectorOneOf: &qdrant.PointsSelector_Filter{Filter: filter},
		},
		Wait: qdrant.PtrOf(true),
	})
	if err != nil {
		return fmt.Errorf("delete qdrant points: %w", err)
	}

	_, err = s.db.ExecContext(ctx, `DELETE FROM documents WHERE id = ?`, documentID)
	return err
}

type DocumentSummary struct {
	ID          string `json:"id"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	ChunkCount  int    `json:"chunk_count"`
	CreatedAt   string `json:"created_at"`
}

func (s *Service) ListDocuments(ctx context.Context) ([]DocumentSummary, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, filename, content_type, chunk_count, created_at FROM documents ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	documents := make([]DocumentSummary, 0)
	for rows.Next() {
		var document DocumentSummary
		if err := rows.Scan(&document.ID, &document.Filename, &document.ContentType, &document.ChunkCount, &document.CreatedAt); err != nil {
			return nil, err
		}
		documents = append(documents, document)
	}

	return documents, nil
}

func BuildContextBlock(chunks []RetrievedChunk) string {
	if len(chunks) == 0 {
		return ""
	}

	type dedupeKey struct {
		Filename string
		Text     string
	}
	seen := map[dedupeKey]struct{}{}
	lines := make([]string, 0, len(chunks))
	for _, chunk := range chunks {
		key := dedupeKey{Filename: chunk.Filename, Text: chunk.Text}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		lines = append(lines, fmt.Sprintf("[%s]\n%s", chunk.Filename, strings.TrimSpace(chunk.Text)))
	}

	sort.Strings(lines)
	return "Use the following reference material to inform your response:\n\n" + strings.Join(lines, "\n\n")
}

func payloadString(payload map[string]*qdrant.Value, key string) (string, bool) {
	value, ok := payload[key]
	if !ok || value == nil {
		return "", false
	}

	kind := value.GetKind()
	stringValue, ok := kind.(*qdrant.Value_StringValue)
	if !ok {
		return "", false
	}
	return stringValue.StringValue, true
}

func chunkText(text string, size int, overlap int) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}
	if size <= overlap {
		overlap = 0
	}

	chunks := make([]string, 0)
	start := 0
	for start < len(words) {
		end := start + size
		if end > len(words) {
			end = len(words)
		}
		chunks = append(chunks, strings.Join(words[start:end], " "))
		if end == len(words) {
			break
		}
		start = end - overlap
	}

	return chunks
}
