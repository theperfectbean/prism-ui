# Plan: Prism → Perplexity-Style Research Interface

**Summary:** This refactor simplifies Prism from a developer control panel into a clean research interface. The core change is introducing **Spaces** — persistent workspaces that own instructions, documents, and conversations — replacing the fragmented role + document selection workflow. The backend chat pipeline is retargeted to load Space context automatically. The frontend is restructured around a centered prompt empty state and a clean sidebar, with all configuration moved into Space settings panels. The multi-column comparison UI is fully deleted. The role system is removed. The SSE streaming pipeline, RAG service, document ingestion, conversation storage, and model worker are all retained without modification.

---

## 1. Refactor Strategy: Remove / Simplify / Retain

**Delete entirely:**
- `frontend/src/lib/components/ChatColumn.svelte` — not mounted, replaced
- `frontend/src/lib/components/ColumnSelector.svelte` — multi-column remnant
- `frontend/src/lib/components/RoleBuilder.svelte` — replaced by Space settings panel
- `frontend/src/lib/components/RoleList.svelte` — replaced by Spaces section in sidebar
- `frontend/src/lib/components/ModelComparison.svelte` — replaced by a single-response renderer
- `frontend/src/lib/components/CustomDropdown.svelte` — replaced by a simpler inline selector
- `frontend/src/lib/stores/roles.ts` — roles concept removed
- Dead variables in `frontend/src/routes/+page.svelte`: `columnErrors`, `activeMobileColumn`, `mobileMode`
- `backend/internal/api/roles_handlers.go` — roles API removed
- Role-related routes (`GET/POST/PUT/DELETE /api/roles`) from `backend/internal/api/router.go`

**Simplify:**
- `frontend/src/lib/stores/chat.ts` — remove `activeModels: ActiveModel[]` (multi-slot), `maxModels`; replace with `selectedModel: string` (single value); remove `responses[]` array from `ConversationTurn`, use a single `response` object
- `frontend/src/lib/stores/models.ts` — fix type from `string[]` to `ActiveModelInfo[]`
- `frontend/src/lib/components/ChatInput.svelte` — remove embedded `<ColumnSelector>`, add a small model chip/button that opens a contextual model picker
- `frontend/src/routes/+page.svelte` — gut multi-column rendering; replace `<ModelComparison>` with a simple response block; implement centered empty state
- `frontend/src/lib/api.ts` — update `ChatStreamParams` (`models: string[]` → `model: string`, `role_id` → `space_id`); add Space CRUD functions
- `backend/internal/api/chat_handler.go` — replace `RoleID` with `SpaceID`; collapse multi-model fanout to single model; keep SSE structure but emit only column 0 events

**Retain without modification:**
- `backend/internal/gateway/client.go` and `backend/internal/gateway/stream.go` — SSE pipeline unchanged
- `backend/internal/rag/service.go` and `backend/internal/rag/extract.go` — RAG pipeline unchanged
- `backend/internal/worker/openrouter.go` — model sync unchanged
- `backend/internal/api/document_handlers.go` — document ingestion unchanged
- `backend/internal/api/conversations_handler.go` — minimal additions only
- `backend/migrations/` — additive migrations only

---

## 2. Database Migration Plan

Add a new migration (003) — purely additive, no destructive changes to existing tables.

**New table: `spaces`**
```sql
CREATE TABLE IF NOT EXISTS spaces (
  id           TEXT PRIMARY KEY,
  name         TEXT NOT NULL,
  instructions TEXT DEFAULT '',
  created_at   DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at   DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

**New table: `space_documents`** (junction, replaces `roles.default_files` JSON array)
```sql
CREATE TABLE IF NOT EXISTS space_documents (
  space_id    TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
  document_id TEXT NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
  PRIMARY KEY (space_id, document_id)
);
```

**Alter table: `conversations`** — add nullable foreign key
```sql
ALTER TABLE conversations ADD COLUMN space_id TEXT REFERENCES spaces(id);
```

**Migration safety:** SQLite has no `IF NOT EXISTS` clause for `ALTER TABLE ADD COLUMN`. Since the current migration system is fully idempotent (`CREATE TABLE IF NOT EXISTS` re-run on every startup), a bare `ALTER TABLE` would crash on second launch with "duplicate column name". The migration must guard this with a `PRAGMA table_info(conversations)` check: query the column list first, and only execute the `ALTER TABLE` if `space_id` is not already present. Implement as a Go helper within `runMigrations`:
```go
func addColumnIfNotExists(db *sql.DB, table, column, columnDef string) error {
    rows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
    if err != nil { return err }
    defer rows.Close()
    for rows.Next() {
        var cid int; var name, ctype string; var notnull int; var dflt *string; var pk int
        if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil { return err }
        if name == column { return nil } // already exists
    }
    _, err = db.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table, column, columnDef))
    return err
}
```
Call as: `addColumnIfNotExists(db, "conversations", "space_id", "TEXT REFERENCES spaces(id)")`. This preserves full idempotency.

**Existing `roles` table:** retained in schema for backward compat; all role-related rows are orphaned but not deleted. The roles API routes are removed at the router level. No data migration required.

**`messages.column_index`:** retained in schema; all new rows will always write `column_index = 0`. When hydrating a conversation, take only the first response per turn (`column_index = 0`) and discard others.

---

## 3. Backend Refactor Plan

**New file: `backend/internal/api/spaces_handlers.go`**
- `listSpacesHandler` — `SELECT id, name, instructions, created_at, updated_at FROM spaces ORDER BY updated_at DESC`
- `createSpaceHandler` — inserts space, responds with created space
- `getSpaceHandler` — fetches space + its `space_documents` joined with `documents`; also returns conversations in this space
- `updateSpaceHandler` — updates `name`, `instructions`, replaces `space_documents` rows in a transaction
- `deleteSpaceHandler` — deletes space; cascade clears `space_documents`; conversations get `space_id = NULL`
- `addSpaceDocumentHandler` — `INSERT OR IGNORE INTO space_documents`
- `removeSpaceDocumentHandler` — `DELETE FROM space_documents WHERE space_id = ? AND document_id = ?`

**New routes in `backend/internal/api/router.go`:**
```
GET    /api/spaces
POST   /api/spaces
GET    /api/spaces/{id}
PUT    /api/spaces/{id}
DELETE /api/spaces/{id}
POST   /api/spaces/{id}/documents
DELETE /api/spaces/{id}/documents/{docId}
```

**Modify: `conversations` endpoints**
- `listConversationsHandler` — add optional `?space_id=` query param filter
- `createConversationHandler` — accept optional `space_id` in body; set on insert
- **`ensureConversation` (in `chat_handler.go`)** — this is a second, implicit conversation creation path used during chat streaming (`INSERT OR IGNORE INTO conversations (id, title)`). It must also accept and persist `space_id`. Both INSERT paths must be updated in lockstep.

**Modify: `backend/internal/api/chat_handler.go`**

Replace the `RoleID` → role lookup block with a `SpaceID` → space lookup block:
1. If `SpaceID` is set: query `spaces` for `instructions`; query `space_documents` joined with `documents` for the document IDs
2. If `instructions` non-empty: prepend as system message (same logic as `loadRoleContext` today)
3. If document IDs found: call `ragService.FetchChunksForDocuments(spaceDocIDs, 2)` and `ragService.SearchChunks` on the query; merge and call `prependSystemContext` (same logic as today)
4. Remove the multi-model fanout loop — accept exactly one model in the request; remove the `outputs []string` slice and mutex; run a single `streamModel` call inline
5. Remove `column_index` parameter from `persistTurn` — always write 0
6. The SSE event type retains its shape but `Column` is always 0 (schema-compatible)

**Simplified `chatStreamRequest`:**
```go
chatStreamRequest {
  ConversationID string
  Model          string   // single model, not []string
  Messages       []gateway.Message
  SpaceID        string   // replaces RoleID
}
```

**Fix multi-turn context:** In `buildMessageHistory` on the frontend, include assistant messages alongside user messages. Currently, `buildMessageHistory` only pushes `{ role: 'user', content }` and completely ignores `turn.responses` — the backend therefore has no prior assistant context for subsequent turns. This severely degrades multi-turn coherence. The fix is frontend-only: iterate `turn.response` (post-simplification) and push `{ role: 'assistant', content }` after each user message.

---

## 4. Frontend Restructuring Plan

### 4a. Sidebar

Replace current content with:

```
[Search box]           ← filters conversation list inline
[+ New Thread]
─── History ────────────
  Today
    Conversation title
    ...
  Yesterday
    ...
  Older
    ...
─── Spaces ─────────────
  Space A
  Space B
  + New Space
```

The role management section is removed entirely. The document manager is no longer accessible from the sidebar top level — it moves into each Space's settings panel.

Keep `Sidebar.svelte` and rewrite its interior; remove `RoleBuilder`, `RoleList`, `DocumentManager` imports from it. The Sidebar currently imports all three at lines 16-18 along with role handler functions (`openRoleBuilder`, `closeRoleBuilder`, `handleSaveRole`, `handleDeleteRole`) — all of these are removed.

### 4b. Main view — empty state

When `turns` is empty, the main area shows only:

```
           [Prism wordmark / logo]
         [centered, full-width prompt box]
```

The prompt box sits in the vertical center of the viewport. No history, no sidebar overflow, no configuration noise. Achieved by a CSS flex column with `justify-content: center` on a `min-height: 100vh` container, toggled to sticky-bottom layout when `turns.length > 0`.

### 4c. Thread view

- Retain the turn-by-turn layout from `+page.svelte`
- Replace `<ModelComparison>` (currently imported at line 2 of `+page.svelte`) with a simple `<ResponseBlock>` component: shows model name as a small label, then response text
- Add markdown rendering (replace raw `pre-wrap` with a lightweight Svelte markdown renderer — `svelte-markdown` or `marked` + `dompurify`)
- Remove all tab UI

### 4d. ChatInput

- Remove `<ColumnSelector>` (currently imported at line 3 of `ChatInput.svelte`) — replace with a small pill showing the selected model name; clicking opens a flat list picker (no custom dropdown component needed — a simple popover `<ul>`)
- Keep file attach button
- Keep auto-resize textarea
- Keep keyboard shortcuts

### 4e. New components

**`SpacePanel.svelte`** — rendered as a right-side panel or expanded sidebar section when a Space is active:
- Space name (editable inline)
- Instructions textarea
- Attached documents list with add/remove (reuses the upload logic from the existing `DocumentManager`)
- Conversations belonging to this space (filtered list)
- Delete space button

**`ResponseBlock.svelte`** — single assistant response with:
- Model label
- Markdown-rendered content
- Copy button
- Streaming skeleton during generation

**`ModelPicker.svelte`** — small popover component embedded in `ChatInput`:
- List of `ActiveModelInfo` grouped by tier (`flagship`, `speed`, `standard`)
- Single selection
- Closes on outside click

### 4f. Stores

- Remove `frontend/src/lib/stores/roles.ts`
- Add `frontend/src/lib/stores/spaces.ts`: `spaces: writable<Space[]>([])`, `activeSpace: writable<string | null>(null)`
- Fix `frontend/src/lib/stores/models.ts`: change type annotation from `writable<string[]>([])` to `writable<ActiveModelInfo[]>([])`
- Simplify `frontend/src/lib/stores/chat.ts`:
  - Add `selectedModel: writable<string>('')`
  - Remove `activeModels: ActiveModel[]` (currently initialized with 2 hardcoded entries: `gpt-4o` and `claude-sonnet` which don't match OpenRouter ID format like `openai/gpt-4o`) and `maxModels` (currently `3`)
  - Change `ConversationTurn.responses: Array<{ model, roleId, content, isStreaming, error? }>` → `ConversationTurn.response: { model, content, isStreaming, error? }`

---

## 5. Components to Delete

| File | Action |
|---|---|
| `frontend/src/lib/components/ChatColumn.svelte` | Delete |
| `frontend/src/lib/components/ColumnSelector.svelte` | Delete |
| `frontend/src/lib/components/RoleBuilder.svelte` | Delete |
| `frontend/src/lib/components/RoleList.svelte` | Delete |
| `frontend/src/lib/components/ModelComparison.svelte` | Delete |
| `frontend/src/lib/components/CustomDropdown.svelte` | Delete |
| `frontend/src/lib/stores/roles.ts` | Delete |
| `backend/internal/api/roles_handlers.go` | Delete |

---

## 6. Phased Implementation Plan

Each phase is independently shippable. The system remains functional after every phase.

### Phase 1 — Codebase cleanup (no UX changes)
1. Delete `ChatColumn.svelte`, `ColumnSelector.svelte`, `CustomDropdown.svelte`, `RoleBuilder.svelte`, `RoleList.svelte`
2. Remove dead variables (`columnErrors`, `activeMobileColumn`, `mobileMode`) from `+page.svelte`
3. Remove `roles.ts` store; remove all role store imports from layout and sidebar
4. Fix `models.ts` store type annotation to `ActiveModelInfo[]`
5. Remove `roles_handlers.go`; remove role routes from router; verify backend compiles
6. Remove role-fetching call from `+layout.svelte` (currently at ~line 39)
7. Remove role management UI from `Sidebar.svelte` — delete `RoleBuilder`/`RoleList`/`DocumentManager` imports (lines 16-18), all role handler functions (`openRoleBuilder`, `closeRoleBuilder`, `handleSaveRole`, `handleDeleteRole`), and corresponding template sections

*Verification:* Frontend compiles, existing chat still works, sidebar renders without roles section.

### Phase 2 — Simplify chat to single model
1. Simplify `ConversationTurn` in `chat.ts`: `responses[]` → single `response`
2. Add `selectedModel` store (single string, default to first curated model on load)
3. Collapse `chatStreamRequest.models[]` → `model: string` in `api.ts`
4. Simplify backend `chatStreamHandler` to single-model flow (remove goroutine fanout, mutex, `outputs` slice — currently at lines 113-124 of `chat_handler.go`)
5. Add `ModelPicker.svelte` popover inside `ChatInput`; wire to `selectedModel` store
6. Replace `<ModelComparison>` with `<ResponseBlock>` in `+page.svelte`
7. Fix `buildMessageHistory` in `+page.svelte` (currently at lines 111-117) to include assistant responses — currently only user messages are sent, meaning the backend has zero multi-turn context

*Verification:* Chat works end-to-end with a single model; model switcher works inline.

### Phase 3 — Empty state redesign
1. Rewrite the page layout CSS in `+page.svelte` and `app.css` to center the prompt box when `turns.length === 0`
2. Add wordmark/logo to empty state
3. Move prompt to sticky bottom when conversation is active

*Verification:* Empty state looks clean; transitions correctly on first send.

### Phase 4 — Spaces: backend
1. Write `003_spaces.sql` migration reference and add DDL inline to `runMigrations` in `db.go`:
   - `CREATE TABLE IF NOT EXISTS spaces ...`
   - `CREATE TABLE IF NOT EXISTS space_documents ...`
   - Use `addColumnIfNotExists` helper for `ALTER TABLE conversations ADD COLUMN space_id` (see §2 for implementation)
2. Implement `spaces_handlers.go` (full CRUD + document attachment endpoints)
3. Add space routes to `router.go`
4. Add `space_id` filter to `listConversationsHandler` and optional `space_id` field to both `createConversationHandler` AND `ensureConversation` in `chat_handler.go`
5. Replace `RoleID` with `SpaceID` in `chatStreamHandler`; implement space context loading

*Verification:* Spaces API returns correct responses; chat with a Space correctly injects instructions and document context.

### Phase 5 — Spaces: frontend
1. Add `spaces.ts` store
2. Implement `SpacePanel.svelte`: instructions editor, document attachment (reuse upload logic from deleted `DocumentManager`), conversations list
3. Add Spaces section to `Sidebar.svelte` below history
4. Wire `activeSpace` store: when user enters a Space, all new conversations get `space_id` set; ChatInput shows Space name as context badge
5. Fetch Spaces on layout mount alongside conversations

*Verification:* Full Space workflow: create Space → attach documents → write instructions → start conversation → context injected → conversation listed under Space.

### Phase 6 — Markdown rendering
1. Install runtime dependencies: `npm install marked dompurify` (or `svelte-markdown`). Note: the frontend currently has **zero runtime dependencies** — only devDependencies. This is the first addition.
2. Replace `pre-wrap` text rendering in `ResponseBlock.svelte` with sanitized HTML output
3. Add syntax highlighting for code blocks (optional, e.g. `highlight.js` or `shiki`)

*Verification:* Assistant responses render with headers, lists, and code blocks correctly.

---

## 7. Areas Already Aligned with Target Design

| Area | Status |
|---|---|
| SSE streaming architecture | Fully aligned. No changes needed. |
| RAG pipeline (Qdrant + chunking + embedding) | Fully aligned. Document context injection logic already exists. |
| Curated model list (OpenRouter worker + `active_models`) | Fully aligned. Single-model selection reuses this as-is. |
| Conversation persistence and history | Fully aligned. Hydration logic in `+page.svelte` reusable. |
| Document ingestion (upload + URL) | Fully aligned. Moving from global to per-Space is additive. |
| `documents` + `document_chunks` schema | Fully aligned. No changes needed. |
| System message injection pattern (`prependSystemContext`) | Fully aligned. Space instructions slot in identically to current role `rules` injection. |

---

## 8. Superseded Artifacts

The existing `PLAN.md` at the workspace root (1,092 lines) contains a prior development plan whose file references have diverged from the actual implementation (e.g., references `rag/ingest.go`, `rag/embed.go`, `rag/store.go`, `roles/roles.go` — none of which exist on disk). This file should be archived or replaced once this refactor plan is adopted.

---

## End-to-End Acceptance Criteria

- Cold start: empty state shown, prompt centered, no configuration visible
- Type a question: response streams in, model label visible, markdown renders
- Change model via inline picker: next response uses new model
- Create a Space: name + instructions + documents attached
- Start thread in Space: instructions injected automatically, RAG retrieves Space documents
- Sidebar: search filters history, Spaces section lists all spaces, clicking a space opens SpacePanel
- Existing conversations from before migration: load correctly, show as unspaced threads
