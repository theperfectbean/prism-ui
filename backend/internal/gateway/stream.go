package gateway

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type StreamChunk struct {
	Token string
	Done  bool
}

type chatCompletionChunk struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
		FinishReason *string `json:"finish_reason"`
	} `json:"choices"`
}

func ParseChatCompletionStream(reader io.Reader, onChunk func(StreamChunk) error) error {
	scanner := bufio.NewScanner(reader)
	buffer := make([]byte, 0, 64*1024)
	scanner.Buffer(buffer, 1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || !strings.HasPrefix(line, "data:") {
			continue
		}

		raw := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if raw == "[DONE]" {
			if err := onChunk(StreamChunk{Done: true}); err != nil {
				return err
			}
			continue
		}

		var parsed chatCompletionChunk
		if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
			continue
		}

		for _, choice := range parsed.Choices {
			if choice.Delta.Content != "" {
				if err := onChunk(StreamChunk{Token: choice.Delta.Content}); err != nil {
					return err
				}
			}

			if choice.FinishReason != nil {
				if err := onChunk(StreamChunk{Done: true}); err != nil {
					return err
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read stream: %w", err)
	}

	return nil
}
