// Command api is the entry point for the DAYChat CS backend. It wires together
// the in-memory store, the websocket hub, and the REST/websocket HTTP routes,
// then starts the server.
package main

import (
	"log"
	"net/http"
	"os"

	"daychat-cs/internal/config"
	httpdelivery "daychat-cs/internal/delivery/http"
	wsdelivery "daychat-cs/internal/delivery/websocket"
	"daychat-cs/internal/store"
	"daychat-cs/pkg/whatsapp"
)

func main() {
	cfg := config.Load()

	// Ensure the local uploads directory exists (dev-only disk storage).
	if err := os.MkdirAll(httpdelivery.UploadDir, 0o755); err != nil {
		log.Fatalf("failed to create uploads dir %q: %v", httpdelivery.UploadDir, err)
	}

	// Initialize Store: PostgreSQL if DatabaseURL is configured, else MemoryStore fallback.
	var st store.Store
	if cfg.DatabaseURL != "" {
		pgStore, err := store.NewPostgresStore(cfg.DatabaseURL)
		if err != nil {
			log.Printf("[POSTGRES ERROR] Could not connect: %v. Falling back to MemoryStore.", err)
			st = store.NewMemoryStore()
		} else {
			log.Println("[POSTGRES SUCCESS] Active database driver: PostgreSQL")
			st = pgStore
		}
	} else {
		log.Println("[STORE INFO] Running with MemoryStore (no DATABASE_URL configured).")
		st = store.NewMemoryStore()
	}

	// Real-time hub.
	hub := wsdelivery.NewHub()
	go hub.Run()

	// WhatsApp Gateway HTTP Client
	waClient := whatsapp.NewClient(cfg.WAGatewayURL, cfg.WebhookSecret)

	// Auth handler.
	auth := httpdelivery.NewAuthHandler(st, cfg.TokenSecret)

	// REST handlers.
	handler := httpdelivery.NewHandler(st, cfg.AllowedOrigin, hub, waClient, cfg.WebhookSecret)

	mux := http.NewServeMux()

	// Register auth routes (public).
	auth.Register(mux)

	// Register REST routes (some protected by auth middleware).
	handler.Register(mux, auth)

	// WebSocket upgrade endpoint. Token is validated before upgrade.
	mux.HandleFunc("GET /ws", func(w http.ResponseWriter, r *http.Request) {
		// Validate token from query param.
		token := r.URL.Query().Get("token")
		if token != "" {
			claims, err := auth.ValidateTokenString(token)
			if err != nil {
				http.Error(w, "invalid or expired token", http.StatusUnauthorized)
				return
			}
			// Override the role query param with the token's role.
			q := r.URL.Query()
			q.Set("role", claims.Role)
			q.Set("entityId", claims.EntityID)
			r.URL.RawQuery = q.Encode()
		}
		wsdelivery.ServeWS(hub, st, waClient, w, r)
	})

	// Simple health check.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	addr := ":" + cfg.Port
	log.Printf("DAYChat CS backend starting")
	log.Printf("  HTTP/REST  : http://localhost%s/api", addr)
	log.Printf("  WebSocket  : ws://localhost%s/ws?role=customer", addr)
	log.Printf("  Uploads    : http://localhost%s/uploads/", addr)
	log.Printf("  CORS origin: %s", cfg.AllowedOrigin)
	log.Printf("  Auth: agent/agent123, customer/customer123")

	// Wrap the mux with CORS middleware.
	if err := http.ListenAndServe(addr, handler.CORS(mux)); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

