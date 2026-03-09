# Prism Refactor Documentation (March 2026)

## Purpose
This refactor shifts Prism from a configuration-heavy developer UX to a simpler research-first UX:
- Single prompt → single streamed answer → follow-ups
- Context hidden behind Spaces
- Sidebar focused on Search, History, and Spaces

It preserves core backend infrastructure (Go API, SQLite, LiteLLM routing, SSE streaming, RAG/Qdrant ingestion).

---

## Scope Delivered

### Backend
- Added Spaces domain and endpoints:
  - `GET /api/spaces`
  - `POST /api/spaces`
  - `GET /api/spaces/{id}`
  - `PUT /api/spaces/{id}`
  - `DELETE /api/spaces/{id}`
  - `POST /api/spaces/{id}/documents`
  - `DELETE /api/spaces/{id}/documents/{docId}`
- Removed role endpoints from router and deleted role handlers.
- Chat streaming contract simplified from multi-model to single-model:
  - request now uses `model` (string) instead of `models[]`
  - request now uses `space_id` instead of `role_id`
- Chat pipeline now loads Space instructions + Space-attached documents and injects them into prompt context.
- Conversation APIs now support `space_id`:
  - optional filter on list (`?space_id=`)
  - create supports optional `space_id`
  - implicit conversation creation path (`ensureConversation`) also persists `space_id`.

### Database
- Added tables:
  - `spaces`
  - `space_documents`
- Added `conversations.space_id` via guarded migration logic.
- Kept `messages.column_index` for compatibility; new writes are single-response (`column_index=0`).

### Frontend
- Removed role and multi-column UX surface.
- Added Spaces state and UI wiring.
- Sidebar restructured to:
  - Search
  - New Thread
  - History (Today/Yesterday/Older)
  - Spaces (+ New)
- Chat input simplified to a single model picker.
- Main thread rendering simplified to one response block per turn.
- Empty state redesigned to center prompt + lightweight heading.

---

## Files Added

### Backend
- `backend/internal/api/spaces_handlers.go`
- `backend/internal/worker/openrouter.go`
- `backend/migrations/002_models_table.sql`
- `backend/migrations/003_spaces.sql`

### Frontend
- `frontend/src/lib/components/ModelPicker.svelte`
- `frontend/src/lib/components/ResponseBlock.svelte`
- `frontend/src/lib/components/SpacePanel.svelte`
- `frontend/src/lib/stores/spaces.ts`

### Root
- `plan-prismPerplexityRefactor.prompt.md`
- `REFACTOR.md` (this file)

---

## Files Removed

### Backend
- `backend/internal/api/roles_handlers.go`

### Frontend
- `frontend/src/lib/components/ChatColumn.svelte`
- `frontend/src/lib/components/ColumnSelector.svelte`
- `frontend/src/lib/components/CustomDropdown.svelte`
- `frontend/src/lib/components/ModelComparison.svelte`
- `frontend/src/lib/components/RoleBuilder.svelte`
- `frontend/src/lib/components/RoleList.svelte`
- `frontend/src/lib/stores/roles.ts`

---

## Updated Contracts

### `POST /api/chat/stream`
Old:
```json
{
  "conversation_id": "...",
  "models": ["..."],
  "messages": [...],
  "role_id": "..."
}
```

New:
```json
{
  "conversation_id": "...",
  "model": "openai/gpt-4o",
  "messages": [...],
  "space_id": "space-..."
}
```

### Conversations
- Response now includes optional `space_id`.
- Listing supports optional `space_id` query filter.

### Frontend API types
- Added `Space`, `SpaceDetail`.
- Replaced role APIs with space APIs.

---

## Migration Safety Notes
SQLite does not support `ALTER TABLE ... ADD COLUMN IF NOT EXISTS`.

To avoid startup failures on repeated runs, migration logic checks `PRAGMA table_info(conversations)` before applying `ALTER TABLE conversations ADD COLUMN space_id ...`.

---

## Validation
- Frontend static checks passed:
  - `cd frontend && npm run check`
  - result: **0 errors, 0 warnings**
- Backend compile/test was not executed in this environment because `go` toolchain was unavailable.

---

## Known Follow-ups
- `roles` table remains in schema for backward compatibility, but role APIs/UI are removed.
- Response rendering is currently plain text in `ResponseBlock`; markdown rendering can be added in a follow-up if desired.
- If needed, add a backend test pass once Go is available:
  - `cd backend && go test ./...`
