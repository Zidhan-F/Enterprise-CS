// Package http implements the REST delivery layer for DAYChat CS using the Go
// 1.22 standard-library ServeMux with pattern routing.
package http

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"daychat-cs/internal/models"
	"daychat-cs/internal/store"
)

// UploadDir is the local directory where uploaded files are stored for
// development. In production this would be replaced by object storage.
const UploadDir = "./uploads"

// maxUploadSize caps multipart uploads at 10 MB.
const maxUploadSize = 10 << 20

// Handler bundles the dependencies the REST handlers need.
type Handler struct {
	store         store.Store
	allowedOrigin string
}

// NewHandler constructs a Handler.
func NewHandler(st store.Store, allowedOrigin string) *Handler {
	return &Handler{store: st, allowedOrigin: allowedOrigin}
}

// Register wires all REST routes and the static uploads file server onto mux.
// Protected routes are wrapped with the auth middleware; agent-only routes
// additionally check the role.
func (h *Handler) Register(mux *http.ServeMux, auth *AuthHandler) {
	// Public routes (no auth required).
	mux.HandleFunc("POST /api/upload", h.handleUpload)

	// Protected routes (any authenticated user).
	protectedMux := http.NewServeMux()
	protectedMux.HandleFunc("POST /api/conversations", h.handleCreateConversation)
	protectedMux.HandleFunc("GET /api/conversations/{id}/messages", h.handleGetMessages)

	// Agent-only routes.
	protectedMux.HandleFunc("GET /api/conversations", RoleMiddleware("agent", h.handleListConversations))
	protectedMux.HandleFunc("POST /api/conversations/{id}/assign", RoleMiddleware("agent", h.handleAssignAgent))
	protectedMux.HandleFunc("GET /api/agents", RoleMiddleware("agent", h.handleListAgents))

	// Mount protected routes behind auth middleware.
	mux.Handle("/api/conversations", auth.AuthMiddleware(protectedMux))
	mux.Handle("/api/conversations/", auth.AuthMiddleware(protectedMux))
	mux.Handle("/api/agents", auth.AuthMiddleware(protectedMux))

	// Serve uploaded files as static content at /uploads/.
	fs := http.FileServer(http.Dir(UploadDir))
	mux.Handle("GET /uploads/", http.StripPrefix("/uploads/", fs))
}

// handleUpload accepts a multipart form with a "file" field, stores it on local
// disk under UploadDir with a random name, and returns its public URL.
//
// Production upgrade: instead of writing to local disk, request an S3 presigned
// PUT URL, have the client upload directly to S3, and return the object's
// public (or presigned GET) URL here.
func (h *Handler) handleUpload(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		writeError(w, http.StatusBadRequest, "failed to parse form: "+err.Error())
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing file field: "+err.Error())
		return
	}
	defer file.Close()

	if err := os.MkdirAll(UploadDir, 0o755); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to prepare upload dir: "+err.Error())
		return
	}

	ext := filepath.Ext(header.Filename)
	name := randomName() + ext
	dstPath := filepath.Join(UploadDir, name)

	dst, err := os.Create(dstPath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create file: "+err.Error())
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save file: "+err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{"url": "/uploads/" + name})
}

// createConversationRequest is the body for POST /api/conversations.
type createConversationRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// handleCreateConversation creates a user and an associated conversation.
func (h *Handler) handleCreateConversation(w http.ResponseWriter, r *http.Request) {
	var req createConversationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		req.Name = "Guest"
	}

	user, err := h.store.CreateUser(req.Name, req.Email)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	conv, err := h.store.CreateConversation(user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"conversation": conv,
		"user":         user,
	})
}

// handleListConversations returns every conversation (agent dashboard).
func (h *Handler) handleListConversations(w http.ResponseWriter, r *http.Request) {
	convs, err := h.store.ListConversations()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, convs)
}

// handleGetMessages returns the message history for a conversation.
func (h *Handler) handleGetMessages(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	msgs, err := h.store.GetMessages(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, msgs)
}

// assignAgentRequest is the body for POST /api/conversations/{id}/assign.
type assignAgentRequest struct {
	AgentID string `json:"agentId"`
}

// handleAssignAgent assigns an agent to a conversation and marks it agent_active.
func (h *Handler) handleAssignAgent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req assignAgentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	if strings.TrimSpace(req.AgentID) == "" {
		writeError(w, http.StatusBadRequest, "agentId is required")
		return
	}

	conv, err := h.store.AssignAgent(id, req.AgentID)
	if err != nil {
		if err == store.ErrNotFound {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, conv)
}

// handleListAgents returns all agents.
func (h *Handler) handleListAgents(w http.ResponseWriter, r *http.Request) {
	agents, err := h.store.ListAgents()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, agents)
}

// CORS wraps a handler with permissive CORS suitable for local development,
// allowing the configured frontend origin.
func (h *Handler) CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", h.allowedOrigin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// --- helpers ---

func randomName() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "upload"
	}
	return hex.EncodeToString(b)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("http: failed to encode response: %v", err)
	}
}

// ensure models is referenced so imports stay tidy even if handlers evolve.
var _ = models.StatusBotActive

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
