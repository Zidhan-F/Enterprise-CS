# DAYChat CS — Frontend

Clean, enterprise-grade customer service UI for the DAYChat CS platform, built
with React 18 + Vite. It talks to the Go backend (REST + WebSocket) on
`http://localhost:8080` through the Vite dev proxy.

## Features

- **Customer widget** (`Customer` tab): pre-chat form → live chat. The bot greets
  first, then a human agent can take over. Supports text and image messages.
- **Agent dashboard** (`Agent Dashboard` tab): multi-pane layout listing all
  conversations (auto-refresh every 5s + manual refresh), full history on open,
  "Take over" to assign the seeded agent, and reply as agent.
- White/blue professional theme, minimal inline SVG icons, no emojis, responsive.

## Tech

- React 18, Vite, JavaScript (`.jsx`)
- Zustand for global state (`src/store/chatStore.js`)
- Custom `useWebSocket` hook (`src/hooks/useWebSocket.js`)
- Plain CSS (theme variables in `src/index.css`)

## Run

```bash
npm install
npm run dev     # http://localhost:5173
```

Make sure the Go backend is running on `:8080` (the Vite proxy forwards
`/api`, `/ws`, and `/uploads`).

```bash
npm run build   # production build into dist/
npm run preview # serve the build locally
```

## Project structure

```
src/
  assets/
  components/   ChatBubble, Composer, StatusBadge, Icon
  features/
    admin/      AgentDashboard
    chat/       CustomerChat
  hooks/        useWebSocket
  lib/          api (REST client)
  store/        chatStore (Zustand)
  utils/        format helpers
  App.jsx / main.jsx
```
