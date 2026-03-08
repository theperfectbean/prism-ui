# Prism UI — Development Plan

**Multi-Model AI Interface**
Generated: March 8, 2026

---

## Summary

A containerized multi-model AI chat interface with a Go backend (chi router, SQLite, Qdrant), SvelteKit frontend, and LiteLLM gateway. Users compare 2–3 model outputs side-by-side, define custom AI personas via a Dynamic Role Builder, and ground responses in uploaded documents (RAG) across all common file formats plus URLs. No inline citations. Deployed via Docker Compose on Arch/CachyOS, accessed from a Chromebook Plus browser.

---

## Technical Architecture

| Layer            | Technology                              | Notes                                      |
| ---------------- | --------------------------------------- | ------------------------------------------ |
| Frontend         | SvelteKit (TypeScript)                  | Unified `.svelte` components, no React     |
| Backend          | Go 1.24+ with chi router               | Native goroutines for concurrent streaming |
| API Gateway      | LiteLLM                                 | OpenAI-compatible passthrough proxy        |
| Vector Database  | Qdrant (Go SDK via gRPC)                | Document embeddings for RAG                |
| Persistence      | SQLite (embedded)                       | Chat history, roles, document metadata     |
| Deployment       | Docker Compose                          | 4-container stack                          |

### Configured Model Providers

| Provider   | Models                                            | Env Var            |
| ---------- | ------------------------------------------------- | ------------------ |
| OpenAI     | `gpt-4o`, `gpt-4o-mini`                           | `OPENAI_API_KEY`   |
| Anthropic  | `claude-sonnet-4-20250514`, `claude-3.5-haiku`   | `ANTHROPIC_API_KEY`|
| Google     | `gemini-2.0-flash`, `gemini-2.5-pro`              | `GEMINI_API_KEY`   |
| (Embedding)| `text-embedding-3-small` (1536 dims)              | `OPENAI_API_KEY`   |

---

## File Structure

```
prism-ui/
├── backend/
│   ├── cmd/prism/
│   │   └── main.go                  # Entrypoint
│   ├── internal/
│   │   ├── api/
│   │   │   ├── router.go            # chi route definitions
│   │   │   └── chat_handler.go      # SSE streaming chat endpoint
│   │   ├── models/
│   │   │   └── db.go                # SQLite init + migrations
│   │   ├── rag/
│   │   │   ├── ingest.go            # Document parsing + chunking
│   │   │   ├── embed.go             # LiteLLM embeddings client
│   │   │   └── store.go             # Qdrant upsert + search
│   │   ├── gateway/
│   │   │   ├── client.go            # LiteLLM HTTP client
│   │   │   └── stream.go            # SSE parser
│   │   └── roles/
│   │       └── roles.go             # Role/persona CRUD
│   ├── migrations/
│   │   └── 001_init.sql
│   ├── go.mod
│   ├── go.sum
│   └── Dockerfile
├── frontend/
│   ├── src/
│   │   ├── lib/
│   │   │   ├── components/
│   │   │   │   ├── Sidebar.svelte
│   │   │   │   ├── ChatColumn.svelte
│   │   │   │   ├── ChatInput.svelte
│   │   │   │   ├── ColumnSelector.svelte
│   │   │   │   ├── RoleBuilder.svelte
│   │   │   │   ├── RoleList.svelte
│   │   │   │   ├── DocumentManager.svelte
│   │   │   │   └── SkeletonLoader.svelte
│   │   │   ├── stores/
│   │   │   │   ├── chat.ts
│   │   │   │   ├── sidebar.ts
│   │   │   │   ├── roles.ts
│   │   │   │   └── models.ts
│   │   │   └── api.ts               # Typed fetch helpers
│   │   ├── routes/
│   │   │   ├── +layout.svelte
│   │   │   └── +page.svelte
│   │   ├── app.css
│   │   └── app.html
│   ├── static/
│   ├── package.json
│   ├── svelte.config.js
│   ├── vite.config.js
│   └── Dockerfile
├── config/
│   └── litellm_config.yaml
├── docker-compose.yml
├── docker-compose.override.yml      # Dev overrides (hot reload)
├── Makefile
├── .env.example
├── .gitignore
└── PLAN.md
```

---

## Phase 0 — Repository & Docker Scaffold

**Goal:** Establish the monorepo structure, Docker Compose stack, and confirm all four services start cleanly.

### Tasks

1. Initialize Git repo at project root with `.gitignore` covering:
   - Go binaries, `node_modules/`, `.svelte-kit/`, `qdrant_data/`, `*.db`, `.env`

2. Create the full directory layout shown above (empty placeholder files where needed).

3. Write `docker-compose.yml` with four services:

   | Service    | Image                                              | Ports             | Volumes / Mounts                              |
   | ---------- | -------------------------------------------------- | ----------------- | --------------------------------------------- |
   | `qdrant`   | `qdrant/qdrant:latest`                              | `6333:6333`, `6334:6334` | `./qdrant_data:/qdrant/storage`         |
   | `litellm`  | `docker.litellm.ai/berriai/litellm:main-latest`    | `4000:4000`       | `./config/litellm_config.yaml:/app/config.yaml` |
   | `backend`  | Build from `./backend/Dockerfile`                   | `8080:8080`       | Depends on `qdrant`, `litellm`                |
   | `frontend` | Build from `./frontend/Dockerfile`                  | `5173:5173` (dev) / `3000:3000` (prod) | Depends on `backend`      |

4. Write `config/litellm_config.yaml`:
   ```yaml
   model_list:
     - model_name: gpt-4o
       litellm_params:
         model: openai/gpt-4o
         api_key: os.environ/OPENAI_API_KEY
     - model_name: gpt-4o-mini
       litellm_params:
         model: openai/gpt-4o-mini
         api_key: os.environ/OPENAI_API_KEY
     - model_name: claude-sonnet
       litellm_params:
         model: anthropic/claude-sonnet-4-20250514
         api_key: os.environ/ANTHROPIC_API_KEY
     - model_name: claude-haiku
       litellm_params:
         model: anthropic/claude-3.5-haiku
         api_key: os.environ/ANTHROPIC_API_KEY
     - model_name: gemini-flash
       litellm_params:
         model: gemini/gemini-2.0-flash
         api_key: os.environ/GEMINI_API_KEY
     - model_name: gemini-pro
       litellm_params:
         model: gemini/gemini-2.5-pro
         api_key: os.environ/GEMINI_API_KEY
     - model_name: text-embedding-3-small
       litellm_params:
         model: openai/text-embedding-3-small
         api_key: os.environ/OPENAI_API_KEY
   ```

5. Write `backend/Dockerfile` — multi-stage build:
   - **Build stage:** `golang:1.23-alpine`, `CGO_ENABLED=1` (for SQLite), install `gcc musl-dev`
   - **Runtime stage:** `alpine:latest`, copy binary, non-root user, expose `8080`, `HEALTHCHECK` on `/api/health`

6. Write `frontend/Dockerfile` — multi-stage build:
   - **Build stage:** `node:22-alpine`, `npm ci`, `npm run build`
   - **Runtime stage:** `node:22-alpine`, copy build output, non-root user, expose `3000`

7. Write `.env.example`:
   ```
   OPENAI_API_KEY=sk-your-openai-key
   ANTHROPIC_API_KEY=sk-ant-your-anthropic-key
   GEMINI_API_KEY=your-gemini-key
   LITELLM_MASTER_KEY=sk-prism-master-key
   ```

### Verification

```bash
docker compose up --build
curl http://localhost:4000/models          # LiteLLM returns model list
curl http://localhost:6333/dashboard       # Qdrant dashboard loads
```

---

## Phase 1 — Go Backend Foundation

**Goal:** HTTP server with chi router, SQLite persistence, health checks, and CORS.

### Tasks

1. Initialize Go module:
   ```bash
   cd backend && go mod init github.com/gary/prism-ui/backend
   ```

2. Install dependencies:
   ```bash
   go get github.com/go-chi/chi/v5
   go get github.com/go-chi/cors
   go get github.com/mattn/go-sqlite3
   go get github.com/qdrant/go-client
   ```

3. Create `cmd/prism/main.go`:
   - Read config from environment variables (`DB_PATH`, `QDRANT_HOST`, `QDRANT_PORT`, `LITELLM_URL`)
   - Initialize SQLite database
   - Create chi router with middleware (Logger, Recoverer, CORS)
   - Start HTTP server on `:8080`

4. Create `internal/models/db.go`:
   - Initialize SQLite at path from `DB_PATH` env (default `/data/prism.db`)
   - Run migrations on startup
   - **Tables:**

   ```sql
   CREATE TABLE conversations (
       id         TEXT PRIMARY KEY,
       title      TEXT NOT NULL DEFAULT 'New Chat',
       created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
       updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
   );

   CREATE TABLE messages (
       id              TEXT PRIMARY KEY,
       conversation_id TEXT NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
       column_index    INTEGER NOT NULL DEFAULT 0,
       role            TEXT NOT NULL,
       content         TEXT NOT NULL,
       model           TEXT,
       created_at      DATETIME DEFAULT CURRENT_TIMESTAMP
   );

   CREATE TABLE roles (
       id            TEXT PRIMARY KEY,
       name          TEXT NOT NULL,
       rules         TEXT NOT NULL DEFAULT '',
       default_files TEXT NOT NULL DEFAULT '[]',
       created_at    DATETIME DEFAULT CURRENT_TIMESTAMP,
       updated_at    DATETIME DEFAULT CURRENT_TIMESTAMP
   );

   CREATE TABLE documents (
       id           TEXT PRIMARY KEY,
       filename     TEXT NOT NULL,
       content_type TEXT NOT NULL,
       chunk_count  INTEGER NOT NULL DEFAULT 0,
       created_at   DATETIME DEFAULT CURRENT_TIMESTAMP
   );
   ```

5. Create `internal/api/router.go` — mount all routes:

   | Method   | Path                      | Handler                    |
   | -------- | ------------------------- | -------------------------- |
   | `GET`    | `/api/health`             | Health check               |
   | `GET`    | `/api/models`             | Proxy to LiteLLM `/models` |
   | `GET`    | `/api/conversations`      | List conversations         |
   | `POST`   | `/api/conversations`      | Create conversation        |
   | `GET`    | `/api/conversations/{id}` | Get conversation + messages|
   | `DELETE` | `/api/conversations/{id}` | Delete conversation        |
   | `POST`   | `/api/chat/stream`        | Streaming chat (Phase 2)   |
   | `GET`    | `/api/roles`              | List roles                 |
   | `POST`   | `/api/roles`              | Create role                |
   | `PUT`    | `/api/roles/{id}`         | Update role                |
   | `DELETE` | `/api/roles/{id}`         | Delete role                |
   | `GET`    | `/api/documents`          | List documents             |
   | `POST`   | `/api/documents/upload`   | Upload document (Phase 3)  |
   | `POST`   | `/api/documents/url`      | Ingest URL (Phase 3)       |
   | `DELETE` | `/api/documents/{id}`     | Delete document            |

6. Configure CORS to allow origins `http://localhost:5173` and `http://localhost:3000`.

### Verification

```bash
curl http://localhost:8080/api/health
# → {"status":"ok"}

curl http://localhost:8080/api/models
# → proxied model list from LiteLLM
```

---

## Phase 2 — Gateway Integration (Streaming Chat)

**Goal:** The Go backend receives a chat request, fans out to 1–3 models concurrently via LiteLLM, and relays SSE streams back to the client.

### Tasks

1. Create `internal/gateway/client.go`:
   - HTTP client that POSTs to `http://litellm:4000/chat/completions` with `"stream": true`
   - Accepts: model name, messages array, system prompt
   - Returns: `io.ReadCloser` for the SSE response body

2. Create `internal/gateway/stream.go`:
   - SSE line parser: reads `data: {...}` lines from the LiteLLM response
   - Extracts `choices[0].delta.content` from each chunk
   - Emits parsed tokens via a channel or callback

3. Create `internal/api/chat_handler.go` — `POST /api/chat/stream`:

   **Request body:**
   ```json
   {
     "conversation_id": "uuid-here",
     "models": ["gpt-4o", "claude-sonnet"],
     "messages": [
       {"role": "user", "content": "Explain quantum computing"}
     ],
     "role_id": "optional-role-uuid"
   }
   ```

   **Processing logic:**
   - If `role_id` provided → load role from SQLite, prepend rules as system message
   - If RAG is configured (Phase 3) → query Qdrant, inject context into system message
   - Launch **one goroutine per model** (max 3)
   - Each goroutine streams from LiteLLM independently
   - Multiplex all streams into a single SSE response, tagged by column index:

   **SSE output format:**
   ```
   data: {"column": 0, "model": "gpt-4o", "token": "Quantum"}

   data: {"column": 1, "model": "claude-sonnet", "token": "Let me"}

   data: {"column": 0, "model": "gpt-4o", "token": " computing"}

   data: {"column": 0, "model": "gpt-4o", "done": true}

   data: {"column": 1, "model": "claude-sonnet", "done": true}
   ```

   - On stream completion, persist full messages to SQLite
   - **Error isolation:** if one model errors, send error event for that column only; other columns continue

4. Set response headers for SSE:
   ```
   Content-Type: text/event-stream
   Cache-Control: no-cache
   Connection: keep-alive
   ```

### Verification

```bash
curl -N -X POST http://localhost:8080/api/chat/stream \
  -H "Content-Type: application/json" \
  -d '{"models":["gpt-4o"],"messages":[{"role":"user","content":"hello"}]}'
# → streamed SSE data with column-tagged tokens
```

---

## Phase 3 — RAG Pipeline (Document Ingestion + Retrieval)

**Goal:** Users upload documents, content is chunked and embedded into Qdrant, and relevant chunks are injected into the system prompt before generation.

### Tasks

1. Create `internal/rag/ingest.go`:

   **Supported formats:**

   | Format | Go Library                                    |
   | ------ | --------------------------------------------- |
   | PDF    | `github.com/ledongthuc/pdf`                   |
   | DOCX   | `github.com/nguyenthenguyen/docx`             |
   | HTML   | `github.com/PuerkitoBio/goquery`              |
   | URL    | `net/http` fetch → goquery text extraction    |
   | TXT    | Direct `io.ReadAll`                           |
   | MD     | Direct `io.ReadAll`                           |

   **Chunking strategy:**
   - Split extracted text into ~512-token segments
   - 50-token overlap between consecutive chunks
   - Store chunk metadata: `document_id`, `chunk_index`, `filename`

2. Create `internal/rag/embed.go`:
   - Call LiteLLM `POST /embeddings` with model `text-embedding-3-small`
   - Input: chunk text → Output: `[]float32` (1536 dimensions)
   - Batch embeddings where possible (up to 100 chunks per request)

3. Create `internal/rag/store.go`:
   - On startup, ensure Qdrant collection `prism_docs` exists:
     ```
     Vector size: 1536
     Distance:    Cosine
     ```
   - **Upsert:** each chunk → point with vector + payload `{document_id, chunk_index, text, filename}`
   - **Search:** embed user query → search top-K (K=5) nearest chunks → return text
   - **Delete:** remove all points matching a `document_id`

4. Integrate RAG into chat handler (`chat_handler.go`):
   - Before calling LiteLLM, query Qdrant with the user's latest message
   - If relevant chunks found, prepend to system message:
     ```
     Use the following reference material to inform your response:

     [chunk 1 text]

     [chunk 2 text]
     ```
   - **No citation formatting** — the AI synthesizes information naturally
   - If the active role has `default_files`, always include those documents' chunks regardless of relevance score

5. Implement API handlers:
   - `POST /api/documents/upload` — multipart form, extract text, chunk, embed, store in Qdrant + SQLite
   - `POST /api/documents/url` — JSON body `{"url": "..."}`, fetch page, extract text, same pipeline
   - `GET /api/documents` — list all from SQLite
   - `DELETE /api/documents/{id}` — delete from SQLite + remove vectors from Qdrant

6. Add `text-embedding-3-small` to `litellm_config.yaml` (already included in Phase 0 config).

### Verification

```bash
# Upload a test document
curl -F "file=@test.pdf" http://localhost:8080/api/documents/upload

# Chat about its content — response should incorporate document info naturally
curl -N -X POST http://localhost:8080/api/chat/stream \
  -H "Content-Type: application/json" \
  -d '{"models":["gpt-4o"],"messages":[{"role":"user","content":"What does the document say about X?"}]}'
```

---

## Phase 4 — SvelteKit Frontend Shell

**Goal:** SvelteKit app with layout skeleton, API client, and stores.

### Tasks

1. Scaffold the project:
   ```bash
   cd frontend
   npx sv create . --template skeleton --types ts
   npm install
   ```

2. Install additional dependencies:
   ```bash
   npm install svelte-markdown
   npm install -D @sveltejs/adapter-node
   ```

3. Configure `svelte.config.js`:
   - Use `@sveltejs/adapter-node` for Docker production builds
   - Output directory: `build`

4. Configure `vite.config.js`:
   - Proxy `/api` to `http://backend:8080` during development:
     ```js
     server: {
       proxy: {
         '/api': 'http://localhost:8080'
       }
     }
     ```

5. Create `src/app.css` — global styles:
   - CSS custom properties for theming (dark mode default):
     ```css
     :root {
       --bg-primary: #1a1a2e;
       --bg-secondary: #16213e;
       --bg-surface: #0f3460;
       --text-primary: #e4e6eb;
       --text-secondary: #b0b3b8;
       --accent: #7c3aed;
       --sidebar-width: 280px;
       --transition-speed: 300ms;
     }

     [data-theme="light"] {
       --bg-primary: #ffffff;
       --bg-secondary: #f5f5f5;
       /* ... */
     }
     ```
   - System font stack optimized for Chromebook rendering
   - Sidebar push transition: `transition: margin-left 300ms cubic-bezier(0.4, 0, 0.2, 1)`

6. Create `src/lib/api.ts` — typed fetch helpers:
   - `fetchModels(): Promise<Model[]>`
   - `streamChat(params: ChatRequest): Promise<ReadableStreamDefaultReader>`
   - `fetchConversations()`, `createConversation()`, `deleteConversation(id)`
   - `fetchRoles()`, `createRole(role)`, `updateRole(id, role)`, `deleteRole(id)`
   - `uploadDocument(file: File)`, `submitUrl(url: string)`, `fetchDocuments()`, `deleteDocument(id)`

7. Create Svelte stores in `src/lib/stores/`:

   **`chat.ts`:**
   - `conversations` — writable store, array of conversation summaries
   - `activeConversation` — writable store, current conversation ID
   - `columns` — writable store, array of `{ model: string, messages: Message[], isStreaming: boolean }`
   - `columnCount` — writable store, `2 | 3`

   **`sidebar.ts`:**
   - `sidebarOpen` — writable store, boolean (default `true`)

   **`roles.ts`:**
   - `roles` — writable store, array of role objects
   - `activeRole` — writable store, current role ID or null

   **`models.ts`:**
   - `availableModels` — writable store, populated from `/api/models` on app load

8. Create `src/routes/+layout.svelte`:
   - Top-level flex container: `<aside>` (sidebar) + `<main>` (content)
   - On mount: fetch models, fetch conversations
   - Import and apply `app.css`

### Verification

```bash
npm run dev
# App shell loads at http://localhost:5173, no console errors
```

---

## Phase 5 — Sidebar Component

**Goal:** Perplexity-style collapsible sidebar with conversation list and navigation.

### Tasks

1. Create `src/lib/components/Sidebar.svelte`:

   **Structure:**
   ```
   ┌──────────────────────┐
   │ ☰  Prism             │  ← Sticky header + toggle
   ├──────────────────────┤
   │ [+ New Chat]         │  ← Prominent button
   ├──────────────────────┤
   │ Today                │
   │   Chat about X...    │  ← Conversation items
   │   Chat about Y...    │
   │ Yesterday            │
   │   Chat about Z...    │
   ├──────────────────────┤
   │ 📄 Documents         │  ← Opens DocumentManager
   │ 🎭 Roles             │  ← Opens RoleBuilder
   ├──────────────────────┤
   │ ☀/🌙 Theme Toggle    │  ← Footer
   └──────────────────────┘
   ```

   **Behavior:**
   - Fixed width: `280px`
   - When collapsed: `margin-left: -280px` → main content expands (CSS push, not overlay)
   - Transition: `300ms cubic-bezier(0.4, 0, 0.2, 1)`
   - Toggle button always visible (positioned at the edge)
   - Active conversation highlighted with accent color
   - Conversations grouped: Today / Yesterday / Older

2. Add touch gesture support:
   - Swipe right from left edge → open sidebar
   - Swipe left on sidebar → close sidebar
   - For Chromebook tablet mode compatibility

3. Wire all navigation actions to Svelte stores.

### Verification

- Sidebar opens/closes with smooth 300ms push animation
- Main content reflows (not hidden behind sidebar)
- "New Chat" creates a conversation entry in the list
- Touch swipe gestures work

---

## Phase 6 — Chat Interface (Multi-Column Streaming)

**Goal:** The core chat experience — 2–3 columns streaming responses concurrently.

### Tasks

1. Create `src/lib/components/ChatColumn.svelte`:

   **Layout:**
   ```
   ┌──────────────────────────────┐
   │ Model: [GPT-4o ▾]  Role: [▾]│  ← Sticky header with dropdowns
   ├──────────────────────────────┤
   │                              │
   │  User: How does X work?      │
   │                              │
   │  Assistant: X works by...    │  ← Scrollable message area
   │                              │
   │  ████████████████            │  ← Skeleton loader (when streaming)
   │  ████████████                │
   │  ██████████████████          │
   │                              │
   └──────────────────────────────┘
   ```

   - **Sticky header** with two dropdowns:
     - Model selector (from `availableModels` store) — changing mid-thread applies to next message
     - Role selector (from `roles` store) — changing mid-thread applies to next message
   - **Message list:** scrollable, each message shows role label + Markdown-rendered content (via `svelte-markdown`)
   - **Skeleton loader** (`SkeletonLoader.svelte`): 3 animated pulsing lines, shown when `isStreaming === true`
   - **Auto-scroll:** scroll to bottom on new tokens, unless user has scrolled up manually

2. Create `src/lib/components/SkeletonLoader.svelte`:
   - Three `<div>` bars with staggered CSS pulse animation
   - Widths: 100%, 80%, 60% — mimics text line lengths
   - Animation: `@keyframes pulse { 0%, 100% { opacity: 0.4 } 50% { opacity: 1 } }`

3. Create `src/lib/components/ChatInput.svelte`:
   - Full-width input bar **fixed at the bottom**, spanning all columns
   - `<textarea>` with auto-resize (grows with content, max 200px height)
   - **Enter** to send, **Shift+Enter** for newline
   - Send button (disabled while any column is streaming)
   - "Attach" button → triggers file picker → uploads document via API → references in next message

4. Create `src/lib/components/ColumnSelector.svelte`:
   - Small toggle group in the top header: `[2] [3]`
   - Updates `columnCount` store
   - CSS grid adjusts: `grid-template-columns: repeat(var(--col-count), 1fr)`

5. Create `src/routes/+page.svelte` — main chat page:

   **On message send:**
   1. Append user message to all columns
   2. Set `isStreaming = true` for each column, show skeleton loaders
   3. Call `streamChat()` with the selected models array
   4. Parse the multiplexed SSE stream from the backend
   5. Route each `{"column": N, "token": "..."}` event to the correct column's message store
   6. On `{"column": N, "done": true}` → set `isStreaming = false` for that column
   7. On error for a column → show inline error in that column only

6. SSE client implementation in `src/lib/api.ts`:
   ```typescript
   async function streamChat(params: ChatRequest, onToken: (col: number, token: string) => void) {
     const response = await fetch('/api/chat/stream', {
       method: 'POST',
       headers: { 'Content-Type': 'application/json' },
       body: JSON.stringify(params)
     });
     const reader = response.body!.getReader();
     const decoder = new TextDecoder();
     // Read chunks, split on newlines, parse "data: {...}" lines
     // Call onToken(column, token) for each parsed event
   }
   ```

### Verification

- Type a message → 2 (or 3) columns stream responses simultaneously
- Different models produce different outputs in each column
- Skeleton loaders appear during generation, disappear on completion
- Model/role dropdowns change settings for the next message
- If one model errors, only that column shows an error; others continue

---

## Phase 7 — Dynamic Role Builder

**Goal:** UI for creating, editing, and managing custom AI personas.

### Tasks

1. Create `src/lib/components/RoleBuilder.svelte`:

   **Layout (modal / slide-over panel):**
   ```
   ┌──────────────────────────────────┐
   │ Create New Assistant        [✕]  │
   ├──────────────────────────────────┤
   │                                  │
   │ What should this assistant       │
   │ be called?                       │
   │ ┌──────────────────────────────┐ │
   │ │ Research Helper              │ │
   │ └──────────────────────────────┘ │
   │                                  │
   │ How should this assistant act?   │
   │ Describe its personality and     │
   │ rules.                           │
   │ ┌──────────────────────────────┐ │
   │ │ Always provide thorough,     │ │
   │ │ well-reasoned answers with   │ │
   │ │ multiple perspectives...     │ │
   │ └──────────────────────────────┘ │
   │                                  │
   │ Which files should this          │
   │ assistant always reference?      │
   │ ┌──────────────────────────────┐ │
   │ │ ☑ project-spec.pdf          │ │
   │ │ ☐ meeting-notes.md          │ │
   │ │ ☑ research-paper.pdf        │ │
   │ └──────────────────────────────┘ │
   │                                  │
   │        [Cancel]  [Save]          │
   └──────────────────────────────────┘
   ```

   - **Name field** — text input, label: "What should this assistant be called?"
   - **Behavior field** — textarea, label: "How should this assistant act? Describe its personality and rules."
   - **Default Files** — checkbox list populated from uploaded documents, label: "Which files should this assistant always reference?"
   - Save button calls `POST /api/roles` (create) or `PUT /api/roles/{id}` (edit)
   - Cancel button closes without saving

2. Create `src/lib/components/RoleList.svelte`:
   - Rendered in the sidebar under "Roles"
   - Each role shows name + truncated behavior preview (first ~60 chars)
   - Click → open RoleBuilder in edit mode
   - Delete icon → confirm dialog → `DELETE /api/roles/{id}`

3. The backend CRUD for roles is already defined in Phase 1. The `default_files` field stores a JSON array of document IDs:
   ```json
   ["doc-uuid-1", "doc-uuid-3"]
   ```

### Verification

- Create a role "Research Helper" with behavior rules and default documents
- Role appears in sidebar list and in the column header's role dropdown
- Select the role in a chat column → system prompt includes the role's rules
- Default documents' content is injected into context automatically

---

## Phase 8 — Document Manager

**Goal:** UI for uploading, viewing, and managing reference documents.

### Tasks

1. Create `src/lib/components/DocumentManager.svelte`:

   **Layout (modal / slide-over panel):**
   ```
   ┌──────────────────────────────────┐
   │ Your Files                  [✕]  │
   ├──────────────────────────────────┤
   │ ┌ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ┐ │
   │   Drop files here or [Browse]   │  ← Drag-and-drop zone
   │ └ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ┘ │
   │                                  │
   │ Add from the web:                │
   │ ┌──────────────────────┐ [Fetch] │  ← URL input
   │ │ https://example.com  │         │
   │ └──────────────────────┘         │
   │                                  │
   │ ┌──────────────────────────────┐ │
   │ │ 📄 project-spec.pdf  12 pcs │✕││
   │ │ 📄 notes.md           3 pcs │✕││  ← Document list
   │ │ 🌐 example.com        8 pcs │✕││
   │ └──────────────────────────────┘ │
   └──────────────────────────────────┘
   ```

   - **Upload zone:** drag-and-drop area + file picker button
   - Accepted file types: `.pdf`, `.txt`, `.md`, `.docx`, `.html`
   - **URL input:** text field + "Fetch" button for web page ingestion
   - **Document list:** cards showing filename, type icon, chunk count ("pcs" = pieces), upload date, delete button
   - **Upload progress:** inline progress bar during upload/processing

2. Wire API calls:
   - File upload → `POST /api/documents/upload` (multipart form data)
   - URL submit → `POST /api/documents/url` (JSON body)
   - List refresh → `GET /api/documents`
   - Delete → `DELETE /api/documents/{id}` + refresh list

### Verification

- Upload a PDF and submit a URL — both appear in the document list with chunk counts
- Delete a document — it disappears from the list
- Chat responses reference the uploaded content when relevant (no citations)

---

## Phase 9 — Polish & Responsiveness

**Goal:** Production-quality UI, Chromebook optimization, error handling.

### Tasks

#### Responsive Layout
- **Below 768px width:** switch to single-column mode with tabs to switch between model outputs (not side-by-side)
- **Sidebar:** defaults to collapsed on narrow screens
- **Touch targets:** minimum 44px for all interactive elements
- **Media queries:** breakpoints at `768px` and `1024px`

#### Error Handling
- **Network errors:** toast notification with retry button (auto-dismiss after 5s)
- **Model errors:** inline error message in the affected column only; other columns continue unaffected
- **Empty states:** friendly messages for:
  - No conversations: "Start a new chat to get going"
  - No documents: "Upload files to give your assistants more context"
  - No roles: "Create an assistant to customize how the AI responds"

#### Performance
- Lazy-load conversation history: paginate at 50 messages per request
- Debounce textarea auto-resize (16ms, rAF)
- `will-change: margin-left` on sidebar for GPU-accelerated compositing
- Virtualized message list for long conversations (if > 200 messages)

#### Accessibility
- Semantic HTML: `<nav>`, `<main>`, `<aside>`, `<article>` for messages
- Keyboard navigation for all interactive elements (Tab, Enter, Escape)
- `aria-live="polite"` on streaming message regions
- Focus management when opening/closing modals
- Skip-to-content link

#### Theming
- **Dark mode** (default) + **light mode** toggle in sidebar footer
- All colors via CSS custom properties — single source of truth
- `prefers-color-scheme` media query for initial theme detection
- Theme preference persisted in `localStorage`

### Verification

- Open on a Chromebook Plus browser at various viewport sizes (360px, 768px, 1024px, 1440px)
- Sidebar push animation runs at 60fps (no jank in DevTools Performance tab)
- Screen reader (ChromeVox) announces new streamed content
- Both themes render correctly with proper contrast ratios

---

## Phase 10 — Production Docker & Deployment

**Goal:** Production-ready containerized stack with health checks, restart policies, and a developer-friendly workflow.

### Tasks

1. **Finalize `backend/Dockerfile`:**
   ```dockerfile
   FROM golang:1.23-alpine AS builder
   RUN apk add --no-cache gcc musl-dev
   WORKDIR /src
   COPY go.mod go.sum ./
   RUN go mod download
   COPY . .
   RUN CGO_ENABLED=1 go build -o /bin/prism ./cmd/prism

   FROM alpine:latest
   RUN apk add --no-cache ca-certificates
   RUN adduser -D -u 1000 prism
   COPY --from=builder /bin/prism /bin/prism
   USER prism
   EXPOSE 8080
   HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- http://localhost:8080/api/health || exit 1
   ENTRYPOINT ["/bin/prism"]
   ```

2. **Finalize `frontend/Dockerfile`:**
   ```dockerfile
   FROM node:22-alpine AS builder
   WORKDIR /app
   COPY package*.json ./
   RUN npm ci
   COPY . .
   RUN npm run build

   FROM node:22-alpine
   RUN adduser -D -u 1000 prism
   WORKDIR /app
   COPY --from=builder /app/build ./build
   COPY --from=builder /app/package.json .
   COPY --from=builder /app/node_modules ./node_modules
   USER prism
   EXPOSE 3000
   ENV ORIGIN=http://localhost:3000
   CMD ["node", "build"]
   ```

3. **Finalize `docker-compose.yml`:**
   ```yaml
   services:
     qdrant:
       image: qdrant/qdrant:latest
       restart: unless-stopped
       ports:
         - "6333:6333"
         - "6334:6334"
       volumes:
         - qdrant_data:/qdrant/storage

     litellm:
       image: docker.litellm.ai/berriai/litellm:main-latest
       restart: unless-stopped
       ports:
         - "4000:4000"
       volumes:
         - ./config/litellm_config.yaml:/app/config.yaml
       environment:
         - LITELLM_MASTER_KEY=${LITELLM_MASTER_KEY}
         - OPENAI_API_KEY=${OPENAI_API_KEY}
         - ANTHROPIC_API_KEY=${ANTHROPIC_API_KEY}
         - GEMINI_API_KEY=${GEMINI_API_KEY}
       command: ["--config", "/app/config.yaml"]

     backend:
       build: ./backend
       restart: unless-stopped
       ports:
         - "8080:8080"
       environment:
         - DB_PATH=/data/prism.db
         - QDRANT_HOST=qdrant
         - QDRANT_PORT=6334
         - LITELLM_URL=http://litellm:4000
       volumes:
         - prism_data:/data
       depends_on:
         qdrant:
           condition: service_healthy
         litellm:
           condition: service_started

     frontend:
       build: ./frontend
       restart: unless-stopped
       ports:
         - "3000:3000"
       environment:
         - ORIGIN=http://localhost:3000
       depends_on:
         - backend

   volumes:
     qdrant_data:
     prism_data:
   ```

4. **Create `docker-compose.override.yml`** (dev mode):
   ```yaml
   services:
     backend:
       build:
         context: ./backend
         target: builder
       command: ["go", "run", "./cmd/prism"]
       volumes:
         - ./backend:/src
       ports:
         - "8080:8080"

     frontend:
       image: node:22-alpine
       working_dir: /app
       command: ["npm", "run", "dev", "--", "--host", "0.0.0.0"]
       volumes:
         - ./frontend:/app
       ports:
         - "5173:5173"
   ```

5. **Create `Makefile`:**
   ```makefile
   .PHONY: dev build up down logs clean

   dev:
   	docker compose up --build

   build:
   	docker compose build

   up:
   	docker compose -f docker-compose.yml up -d

   down:
   	docker compose down

   logs:
   	docker compose logs -f

   clean:
   	docker compose down -v
   	rm -rf qdrant_data
   ```

### Verification

```bash
docker compose up -d
docker compose ps        # All 4 containers healthy/running
```

Open `http://localhost:3000` from a Chromebook Plus browser and run through the full workflow:

1. Create a custom role with behavior rules
2. Upload a document (PDF) and a URL
3. Start a new chat
4. Select 3 different models across the columns
5. Send a message related to the uploaded document
6. Observe: all 3 columns stream concurrently, content reflects the document (no citations), the role's personality is applied
7. Toggle sidebar open/closed — smooth 300ms push animation
8. Switch to light theme
9. Resize browser to mobile width — single-column tab mode activates

---

## Key Design Decisions

| Decision                     | Choice                         | Rationale                                                       |
| ---------------------------- | ------------------------------ | --------------------------------------------------------------- |
| Router                       | chi                            | stdlib-compatible, minimal overhead, idiomatic middleware        |
| Database                     | SQLite                         | Zero-config, no extra container, sufficient for single-user     |
| Embedding model              | text-embedding-3-small (1536d) | Cost-effective, good quality, consistent with OpenAI schema     |
| SSE strategy                 | Single multiplexed stream      | Simpler client, avoids browser connection limits                |
| Sidebar animation            | CSS `margin-left` push         | Content reflows naturally, nothing hidden behind sidebar        |
| Markdown rendering           | svelte-markdown                | Native Svelte component, no React dependency                    |
| Max concurrent columns       | 3 (user-selectable 2–3)       | Balances comparison utility vs. screen real estate              |
| Document context injection   | System prompt prepend          | Simple, universal across all models, no citation formatting     |

---

## Agent Execution Order

Each phase should be fully implemented and verified before proceeding to the next:

```
Phase 0  →  Phase 1  →  Phase 2  →  Phase 3  →  Phase 4  →  Phase 5  →  Phase 6  →  Phase 7  →  Phase 8  →  Phase 9  →  Phase 10 →  Phase 11
  ↑            ↑            ↑            ↑            ↑            ↑            ↑            ↑            ↑            ↑            ↑            ↑
Docker     Backend      Streaming     RAG        Frontend     Sidebar     Chat UI      Roles       Docs       Polish      Deploy      Conversation
Scaffold   Foundation   Gateway       Pipeline   Shell        Component   Columns      Builder     Manager    & A11y      Production  Completion
```

Each phase produces a verifiable checkpoint. Agents should run the verification commands listed at the end of each phase before proceeding.

---

## Agent Git Workflow

The autonomous coding agent assumes absolute responsibility for version control management. The user will not execute Git commands.

### Milestone Commits

Immediately after successful verification of every individual phase or major sub-task, the agent must execute:

```bash
git add .
git commit -m "[Phase X] <Concise description of completed work>"
```

### Refactor Branching

If a phase verification fails and the agent determines a multi-file refactor is required to fix architecture, the agent must:

1. Create and switch to a fix branch (example):
  ```bash
  git checkout -b fix-gateway-routing
  ```
2. Implement the refactor and re-run verification.
3. Merge the fix branch back into `main`.
4. Delete the temporary branch.

### Zero-Prompt Rule

The agent must execute these Git commands via the integrated terminal silently. It must never pause to ask the user to stage files, write commit messages, or approve a commit.

---

## Completed Work So Far (Phase 0 → Phase 11)

This section tracks implementation status and verification outcomes completed in the repository.

### Completed Milestones

| Phase | Status | Commit(s) | Outcome |
| --- | --- | --- | --- |
| Phase 0 | ✅ Complete | `5f48ee4` | Repository scaffolded, Docker baseline in place, compose configuration validated. |
| Phase 1 | ✅ Complete | `099a440` | Go backend foundation added (`/api/health`, `/api/models`, schema + migrations, route skeleton). |
| Phase 2 | ✅ Complete | `5a4fd89` | Concurrent LiteLLM streaming gateway implemented with multiplexed SSE by column. |
| Phase 3 | ✅ Complete | `8e155f3` | RAG backend added: ingestion, embedding calls, Qdrant storage/search, chat context injection. |
| Phase 4 | ✅ Complete | `b4e18ee` | SvelteKit shell, API client, stores, global styling, and layout bootstrapping implemented. |
| Phase 5 | ✅ Complete | `a1ad716` | Collapsible sidebar with 300ms push transition, history grouping, and touch gestures implemented. |
| Phase 6 | ✅ Complete | `11892cc` | 2–3 column chat UI, streaming token routing, per-column model/role selectors, loaders, and input workflow added. |
| Phase 7 | ✅ Complete | `0ab5122`, `a667a97` | Dynamic Role Builder + Role List UI and full backend role CRUD endpoints implemented. |
| Phase 8 | ✅ Complete | `e8681f8` | Document Manager UI added (upload, drag/drop, URL ingest, list, delete) and wired into sidebar. |
| Phase 9 | ✅ Complete | `823e3a9` | Responsive polish shipped: mobile tab mode, toast + retry errors, theme persistence, empty states, and accessibility refinements. |
| Phase 10 | ✅ Complete | `cd317d0`, `8e65441` | Deployment finalized with production compose tuning, development override, Makefile workflows, and updated completion reporting. |
| Phase 11 | ✅ Complete | `b8f543f`, `f6266a0` | Conversation lifecycle completed: backend conversation CRUD endpoints, streamed `conversation_id`, and frontend hydration when switching conversations. |

### Current System State

- Backend, gateway streaming, role CRUD, and document ingestion flows are implemented and build successfully.
- Conversation CRUD API routes are fully implemented (`GET/POST /api/conversations`, `GET/DELETE /api/conversations/{id}`), replacing prior placeholders.
- Frontend supports sidebar navigation, multi-column chat, role management, document management modals, mobile tab mode, theme persistence, and conversation history hydration on selection.
- Build verification has been executed after each completed frontend/backend phase.

### Known Runtime Constraints (Environment-Specific)

- Live model generation and embedding responses depend on valid provider keys in `.env`.
- With placeholder keys, stream/error paths are functional but upstream model/embedding requests return `401`.
- URL ingestion may require valid CA certificates/network policy in target runtime for HTTPS fetches.
