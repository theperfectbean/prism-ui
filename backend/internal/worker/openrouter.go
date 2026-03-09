package worker

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type OpenRouterModel struct {
	ID      string `json:"id"`
	Created int64  `json:"created"`
}

type OpenRouterResponse struct {
	Data []OpenRouterModel `json:"data"`
}

type ProcessedModel struct {
	ID          string
	DisplayName string
	Provider    string
	Tier        string
	Created     int64
}

var (
	dateSuffixRegex = regexp.MustCompile(`(-20\d{2}-?\d{2}-?\d{2}|-\d{4,8}$|:.*$)`)
)

func StartOpenRouterWorker(ctx context.Context, db *sql.DB) {
	// Run initially on startup
	if err := updateModels(ctx, db); err != nil {
		log.Printf("initial openrouter model sync failed: %v", err)
	} else {
		log.Printf("initial openrouter model sync completed")
	}

	ticker := time.NewTicker(24 * time.Hour)
	go func() {
		for {
			select {
			case <-ctx.Done():
				ticker.Stop()
				return
			case <-ticker.C:
				if err := updateModels(ctx, db); err != nil {
					log.Printf("openrouter model sync failed: %v", err)
				} else {
					log.Printf("openrouter model sync completed")
				}
			}
		}
	}()
}

func updateModels(ctx context.Context, db *sql.DB) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://openrouter.ai/api/v1/models", nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var payload OpenRouterResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}

	baseModelMap := make(map[string]ProcessedModel)

	for _, m := range payload.Data {
		id := strings.ToLower(m.ID)

		// 1. Filter provider
		if !strings.HasPrefix(id, "openai/") && !strings.HasPrefix(id, "anthropic/") && !strings.HasPrefix(id, "google/") {
			continue
		}

		// 2. Exclusions
		if containsAny(id, []string{"embed", "vision", "moderation", "instruct", "legacy", "experimental"}) {
			continue
		}

		// 3. Find base model name for deduplication
		baseID := dateSuffixRegex.ReplaceAllString(id, "")
		
		// 4. Assign tier
		tier := "standard"
		if containsAny(id, []string{"opus", "pro", "ultra", "o-series", "o1", "o3"}) {
			tier = "flagship"
		} else if containsAny(id, []string{"sonnet", "flash", "haiku", "mini", "instant"}) {
			tier = "speed"
		}

		// 5. Build display name
		parts := strings.SplitN(m.ID, "/", 2)
		provider := parts[0]
		rawName := parts[1]
		
		// Clean the display name
		cleanName := strings.ReplaceAll(rawName, "-", " ")
		cleanName = strings.ReplaceAll(cleanName, "_", " ")
		caser := cases.Title(language.English)
		displayName := caser.String(cleanName)

		processed := ProcessedModel{
			ID:          m.ID,
			DisplayName: displayName,
			Provider:    provider,
			Tier:        tier,
			Created:     m.Created,
		}

		// Keep highest timestamp version of the base model
		if existing, ok := baseModelMap[baseID]; ok {
			if processed.Created > existing.Created {
				baseModelMap[baseID] = processed
			}
		} else {
			baseModelMap[baseID] = processed
		}
	}

	// 6. DB transaction: clear and insert
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("fail to begin tx: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.Exec("DELETE FROM active_models"); err != nil {
		return fmt.Errorf("fail to clear active_models: %w", err)
	}

	stmt, err := tx.Prepare("INSERT INTO active_models (id, display_name, provider, tier) VALUES (?, ?, ?, ?)")
	if err != nil {
		return fmt.Errorf("fail to prepare statement: %w", err)
	}
	defer stmt.Close()

	// Sort for stable insertion order
	var finalModels []ProcessedModel
	for _, pm := range baseModelMap {
		finalModels = append(finalModels, pm)
	}
	sort.Slice(finalModels, func(i, j int) bool {
		return finalModels[i].ID < finalModels[j].ID
	})

	for _, pm := range finalModels {
		if _, err := stmt.Exec(pm.ID, pm.DisplayName, pm.Provider, pm.Tier); err != nil {
			return fmt.Errorf("fail to insert model %s: %w", pm.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("fail to commit tx: %w", err)
	}

	return nil
}

func containsAny(s string, subs []string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
