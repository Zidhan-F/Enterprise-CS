# DAYChat CS

Real-time customer-service platform with **bot-first routing**, **seamless handoff** to human agents, and **text + image** messaging — built with a **Golang** backend and a **React** frontend. Clean, professional, enterprise-grade white/blue UI.

```
Costumer Service/
├── daychat-backend/     # Golang API gateway + WebSocket server (Standard Go layout)
├── daychat-frontend/    # React (Vite) SPA — customer widget + agent dashboard
├── postman/              # Postman collection + environment (local workspace)
├── PRD.md / TSD.md / Database Scheme.md / ProjectStructure.md
└── README.md
```

---

## Architecture

| Layer | Technology | Notes |
|-------|-----------|-------|
| Frontend | React 18 + Vite, Zustand, custom `useWebSocket` hook | Customer chat widget + multi-session agent dashboard |
| Backend | Go 1.22+, `gorilla/websocket`, std-lib router | Goroutine per client, in-memory `Store` behind an interface |
| Realtime | WebSocket (`/ws`) | Bot-first → handoff → agent |
| Storage (dev) | In-memory `MemoryStore` | Swap to **PostgreSQL** for production (see below) |
| Images (dev) | Local disk `./uploads`, served at `/uploads` | Swap to **S3/MinIO** presigned URLs (see below) |

### Conversation lifecycle
`bot_active` → (customer asks for a human / bot can't help) → `queued` → (agent takes over) → `agent_active` → `resolved`

---

## Prerequisites
- **Go** 1.22 or newer
- **Node.js** 18+ and npm

---

## 1. Run the backend

```bash
cd daychat-backend
go mod tidy        # first time only
go run ./cmd/api
```

The server starts on **http://localhost:8080**.

| Env var | Default | Description |
|---------|---------|-------------|
| `PORT` | `8080` | HTTP/WS port |
| `ALLOWED_ORIGIN` | `http://localhost:5173` | CORS origin for the frontend |

### REST endpoints
| Method | Path | Description |
|--------|------|-------------|
| GET | `/healthz` | Health check |
| GET | `/api/agents` | List agents (a demo agent is seeded) |
| POST | `/api/conversations` | Create a conversation `{name, email}` → `{conversation, user}` |
| GET | `/api/conversations` | List conversations (agent dashboard) |
| GET | `/api/conversations/{id}/messages` | Conversation history |
| POST | `/api/conversations/{id}/assign` | Assign agent `{agentId}` → status `agent_active` |
| POST | `/api/upload` | Multipart field `file` → `{url}` |
| GET | `/uploads/{name}` | Static uploaded image |

### WebSocket
```
ws://localhost:8080/ws?role=customer
ws://localhost:8080/ws?role=agent&conversationId=<id>
```
Frames use the envelope `{ "type": ..., "conversationId": ..., "payload": ... }`:
- **Client → server:** `init` `{role, conversationId?, agentId?}`, `message` `{messageType: "text"|"image", text?, url?}`
- **Server → client:** `history`, `message`, `bot_message`, `agent_joined`, `handoff`, `conversation_update`, `error`

---

## 2. Run the frontend

```bash
cd daychat-frontend
npm install        # first time only
npm run dev
```

Open **http://localhost:5173**. Vite proxies `/api`, `/uploads`, and `/ws` to the backend, so no extra config is needed.

- **Customer** view — pre-chat form → live chat widget. The bot greets first, answers FAQs, and hands off to an agent on request.
- **Agent Dashboard** — list of conversations with live status, "Take over" to claim a session, and reply in real time. Handles multiple concurrent sessions.

> Start the backend **before** the frontend.

---

## 3. Test the API with Postman

The `postman/` folder is a local (file-system) Postman workspace containing:
- **Collection:** `DAYChat CS API` — Health Check, List Agents, Create Conversation, List Conversations, Get Messages, Assign Agent (Handoff), Upload Image, and a **Chat WebSocket (Customer)** request.
- **Environment:** `DAYChat Local` (`baseUrl`, `wsUrl`, `conversationId`, `agentId`).

Requests are ordered to run top-to-bottom: test scripts automatically save `agentId` and `conversationId` into variables so the chained requests (messages, assign) just work. Use the **Collection Runner** for an end-to-end pass, then open the WebSocket request to send live chat frames.

---

## Production upgrade notes

The dev build intentionally avoids external infrastructure so it runs instantly. Two swaps take it to the architecture in `TSD.md`:

### PostgreSQL (persistence)
- The backend accesses data only through the `Store` interface (`internal/store/store.go`). Add a `PostgresStore` implementing the same interface (using the schema in `Database Scheme.md`) and inject it in `cmd/api/main.go` instead of `MemoryStore`.
- For multi-instance message sync, use PostgreSQL `LISTEN/NOTIFY` as the pub/sub layer between server nodes (see `TSD.md` §C).

### S3 / MinIO (image storage)
- Replace the local-disk `POST /api/upload` handler with the presigned-URL flow: `POST /api/upload/presigned-url` returns a temporary S3 PUT URL; the client uploads directly to S3, then sends the resulting object URL over WebSocket. A `pkg/s3` utility stub location is reserved per `ProjectStructure.md`.

### Also recommended for production
- JWT auth for agents/customers (`pkg/jwt`), rate limiting, structured logging, and Dockerizing both services via `docker-compose` (Go API + PostgreSQL + MinIO).
