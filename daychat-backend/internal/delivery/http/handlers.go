// Package http implements the REST delivery layer for DAYChat CS using the Go
// 1.22 standard-library ServeMux with pattern routing.
package http

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"daychat-cs/internal/bot"
	wsdelivery "daychat-cs/internal/delivery/websocket"
	"daychat-cs/internal/models"
	"daychat-cs/internal/store"
	"daychat-cs/pkg/whatsapp"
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
	hub           *wsdelivery.Hub
	waClient      *whatsapp.Client
	webhookSecret string
}

// NewHandler constructs a Handler.
func NewHandler(st store.Store, allowedOrigin string, hub *wsdelivery.Hub, waClient *whatsapp.Client, webhookSecret string) *Handler {
	return &Handler{
		store:         st,
		allowedOrigin: allowedOrigin,
		hub:           hub,
		waClient:      waClient,
		webhookSecret: webhookSecret,
	}
}

// Register wires all REST routes and the static uploads file server onto mux.
// Protected routes are wrapped with the auth middleware; agent-only routes
// additionally check the role.
func (h *Handler) Register(mux *http.ServeMux, auth *AuthHandler) {
	// Public routes (no auth required).
	mux.HandleFunc("POST /api/upload", h.handleUpload)
	mux.HandleFunc("POST /api/webhooks/whatsapp", h.handleWAWebhook)

	// Protected routes (any authenticated user).
	protectedMux := http.NewServeMux()
	protectedMux.HandleFunc("GET /api/conversations/my", h.handleGetMyConversation)
	protectedMux.HandleFunc("POST /api/conversations", h.handleCreateConversation)
	protectedMux.HandleFunc("GET /api/conversations/{id}/messages", h.handleGetMessages)
	protectedMux.HandleFunc("POST /api/conversations/{id}/rating", h.handleCSATRating)
	protectedMux.HandleFunc("POST /api/conversations/{id}/handoff", h.handleHandoffTicket)
	protectedMux.HandleFunc("GET /api/snippets", h.handleListSnippets)
	protectedMux.HandleFunc("POST /api/snippets", h.handleCreateSnippet)
	protectedMux.HandleFunc("PUT /api/snippets/{id}", h.handleUpdateSnippet)
	protectedMux.HandleFunc("DELETE /api/snippets/{id}", h.handleDeleteSnippet)
	protectedMux.HandleFunc("GET /api/models", h.handleListModels)

	// Agent & Admin routes.
	protectedMux.HandleFunc("GET /api/conversations", h.handleListConversations)
	protectedMux.HandleFunc("POST /api/conversations/{id}/assign", h.handleAssignAgent)
	protectedMux.HandleFunc("POST /api/conversations/{id}/resolve", h.handleResolveConversation)
	protectedMux.HandleFunc("DELETE /api/conversations/{id}", h.handleDeleteConversation)
	protectedMux.HandleFunc("GET /api/agents", h.handleListAgents)
	protectedMux.HandleFunc("POST /api/agents", h.handleCreateAgent)
	protectedMux.HandleFunc("PUT /api/agents/{id}", h.handleUpdateAgent)
	protectedMux.HandleFunc("DELETE /api/agents/{id}", h.handleDeleteAgent)
	protectedMux.HandleFunc("GET /api/analytics", h.handleGetAnalytics)
	protectedMux.HandleFunc("GET /api/audit-logs", h.handleListAuditLogs)
	protectedMux.HandleFunc("POST /api/ai/summarize", h.handleAISummarize)
	protectedMux.HandleFunc("POST /api/ai/polish", h.handleAIPolish)

	// Mount protected routes behind auth middleware.
	mux.Handle("/api/conversations", auth.AuthMiddleware(protectedMux))
	mux.Handle("/api/conversations/", auth.AuthMiddleware(protectedMux))
	mux.Handle("/api/agents", auth.AuthMiddleware(protectedMux))
	mux.Handle("/api/agents/", auth.AuthMiddleware(protectedMux))
	mux.Handle("/api/snippets", auth.AuthMiddleware(protectedMux))
	mux.Handle("/api/snippets/", auth.AuthMiddleware(protectedMux))
	mux.Handle("/api/analytics", auth.AuthMiddleware(protectedMux))
	mux.Handle("/api/audit-logs", auth.AuthMiddleware(protectedMux))
	mux.Handle("/api/ai/", auth.AuthMiddleware(protectedMux))
	mux.Handle("/api/models", auth.AuthMiddleware(protectedMux))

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

// handleGetMyConversation retrieves or creates the conversation for the authenticated customer.
func (h *Handler) handleGetMyConversation(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r)
	if claims == nil || claims.EntityID == "" {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	conv, err := h.store.GetLatestConversationForUser(claims.EntityID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			c, createErr := h.store.CreateConversation(claims.EntityID)
			if createErr != nil {
				writeError(w, http.StatusInternalServerError, createErr.Error())
				return
			}
			conv = c
		} else {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}

	msgs, _ := h.store.GetMessages(conv.ID)
	if msgs == nil {
		msgs = []models.Message{}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"conversation": conv,
		"messages":     msgs,
	})
}

// handleCreateConversation creates a user and an associated conversation.
func (h *Handler) handleCreateConversation(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r)
	if claims != nil && claims.Role == "customer" && claims.EntityID != "" {
		conv, err := h.store.GetLatestConversationForUser(claims.EntityID)
		if err == nil {
			msgs, _ := h.store.GetMessages(conv.ID)
			if msgs == nil {
				msgs = []models.Message{}
			}
			writeJSON(w, http.StatusOK, map[string]interface{}{
				"conversation": conv,
				"messages":     msgs,
			})
			return
		}
		c, err := h.store.CreateConversation(claims.EntityID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, map[string]interface{}{
			"conversation": c,
			"messages":     []models.Message{},
		})
		return
	}

	var req createConversationRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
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

// handleResolveConversation updates a conversation's status to resolved (done).
func (h *Handler) handleResolveConversation(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	conv, err := h.store.UpdateStatus(id, models.StatusResolved)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "conversation not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Trigger CSAT Survey via WhatsApp if customer is a WhatsApp user
	if h.waClient != nil {
		go func() {
			user, err := h.store.GetUser(conv.UserID)
			if err == nil && strings.HasSuffix(user.Email, "@whatsapp.user") {
				phone := strings.TrimSuffix(user.Email, "@whatsapp.user")
				if err := h.waClient.SendMessage(phone, bot.CSATSurveyText()); err != nil {
					log.Printf("[WA CSAT] Failed to send CSAT survey to %s: %v", phone, err)
				}
			}
		}()
	}

	writeJSON(w, http.StatusOK, conv)
}

// handleDeleteConversation permanently deletes a conversation and its messages.
func (h *Handler) handleDeleteConversation(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.store.DeleteConversation(id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "conversation not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "conversation deleted"})
}

type handoffTicketRequest struct {
	Category string `json:"category"`
	Priority string `json:"priority"`
	Subject  string `json:"subject"`
}

// handleHandoffTicket updates conversation status to queued with category, priority, and subject.
func (h *Handler) handleHandoffTicket(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req handoffTicketRequest
	_ = json.NewDecoder(r.Body).Decode(&req)

	if strings.TrimSpace(req.Category) == "" {
		req.Category = "Umum"
	}
	if strings.TrimSpace(req.Priority) == "" {
		req.Priority = "medium"
	}

	conv, err := h.store.HandoffTicket(id, req.Category, req.Priority, req.Subject)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "conversation not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Format ticket ID: e.g. #TKT-4CE6C7F0
	shortID := id
	if len(shortID) > 8 {
		shortID = shortID[:8]
	}
	ticketNo := fmt.Sprintf("#TKT-%s", strings.ToUpper(shortID))

	// Add a system notification message into conversation thread
	systemText := fmt.Sprintf("**TIKET BANTUAN DIBUAT** - No. Tiket: **%s**\n- Kategori: **%s**\n- Catatan: %s\n\nMohon tunggu sebentar, agen CS kami sedang dalam proses mengambil alih percakapan Anda.",
		ticketNo, strings.ToUpper(req.Category), req.Subject)
	if strings.TrimSpace(req.Subject) == "" {
		systemText = fmt.Sprintf("**TIKET BANTUAN DIBUAT** - No. Tiket: **%s**\n- Kategori: **%s**\n\nMohon tunggu sebentar, agen CS kami sedang dalam proses mengambil alih percakapan Anda.",
			ticketNo, strings.ToUpper(req.Category))
	}

	_, _ = h.store.AddMessage(models.Message{
		ConversationID: id,
		SenderType:     models.SenderBot,
		SenderID:       "bot",
		MessageType:    models.MessageText,
		Payload:        map[string]interface{}{"text": systemText},
	})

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

type createAgentRequest struct {
	Name       string `json:"name"`
	Department string `json:"department"`
	Username   string `json:"username"`
	Password   string `json:"password"`
}

func (h *Handler) handleCreateAgent(w http.ResponseWriter, r *http.Request) {
	var req createAgentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Username) == "" || strings.TrimSpace(req.Password) == "" {
		writeError(w, http.StatusBadRequest, "name, username, and password are required")
		return
	}
	if strings.TrimSpace(req.Department) == "" {
		req.Department = "Customer Support"
	}

	agent, err := h.store.CreateAgent(req.Name, req.Department, req.Username, req.Password)
	if err != nil {
		if errors.Is(err, store.ErrDuplicateUsername) {
			writeError(w, http.StatusConflict, "username already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, agent)
}

type updateAgentRequest struct {
	Name       string `json:"name"`
	Department string `json:"department"`
}

func (h *Handler) handleUpdateAgent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateAgentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	agent, err := h.store.UpdateAgent(id, req.Name, req.Department)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "agent not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, agent)
}

func (h *Handler) handleDeleteAgent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.store.DeleteAgent(id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "agent deleted successfully"})
}

type csatRequest struct {
	Rating   int    `json:"rating"`
	Feedback string `json:"feedback,omitempty"`
}

func (h *Handler) handleCSATRating(w http.ResponseWriter, r *http.Request) {
	convID := r.PathValue("id")
	if convID == "" {
		writeError(w, http.StatusBadRequest, "conversation ID is required")
		return
	}

	var req csatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if req.Rating < 1 || req.Rating > 5 {
		writeError(w, http.StatusBadRequest, "rating must be between 1 and 5")
		return
	}

	conv, err := h.store.SubmitCSAT(convID, req.Rating, req.Feedback)
	if err != nil {
		writeError(w, http.StatusNotFound, "conversation not found")
		return
	}

	writeJSON(w, http.StatusOK, conv)
}

func (h *Handler) handleListSnippets(w http.ResponseWriter, r *http.Request) {
	snippets, err := h.store.ListSnippets()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list snippets")
		return
	}
	writeJSON(w, http.StatusOK, snippets)
}

type snippetRequest struct {
	Shortcut string `json:"shortcut"`
	Title    string `json:"title"`
	Content  string `json:"content"`
}

func (h *Handler) handleCreateSnippet(w http.ResponseWriter, r *http.Request) {
	var req snippetRequest
	if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.Shortcut) == "" || strings.TrimSpace(req.Title) == "" {
		writeError(w, http.StatusBadRequest, "shortcut and title are required")
		return
	}
	snip, err := h.store.CreateSnippet(req.Shortcut, req.Title, req.Content)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, snip)
}

func (h *Handler) handleUpdateSnippet(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req snippetRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	snip, err := h.store.UpdateSnippet(id, req.Shortcut, req.Title, req.Content)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, snip)
}

func (h *Handler) handleDeleteSnippet(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.store.DeleteSnippet(id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "snippet deleted successfully"})
}

func (h *Handler) handleGetAnalytics(w http.ResponseWriter, r *http.Request) {
	stats, err := h.store.GetAnalytics()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch analytics")
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

func (h *Handler) handleListAuditLogs(w http.ResponseWriter, r *http.Request) {
	logs, err := h.store.ListAuditLogs()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list audit logs")
		return
	}
	writeJSON(w, http.StatusOK, logs)
}

type aiTextRequest struct {
	Text   string `json:"text"`
	ConvID string `json:"convId,omitempty"`
}

func (h *Handler) handleAISummarize(w http.ResponseWriter, r *http.Request) {
	var req aiTextRequest
	_ = decodeJSON(r, &req)

	var chatText string
	if req.ConvID != "" {
		msgs, err := h.store.GetMessages(req.ConvID)
		if err == nil && len(msgs) > 0 {
			var sb strings.Builder
			for _, m := range msgs {
				if text, ok := m.Payload["text"].(string); ok {
					sb.WriteString(m.SenderType)
					sb.WriteString(": ")
					sb.WriteString(text)
					sb.WriteString("\n")
				}
			}
			chatText = sb.String()
		}
	}
	if chatText == "" {
		chatText = req.Text
	}
	if strings.TrimSpace(chatText) == "" {
		writeError(w, http.StatusBadRequest, "no text to summarize")
		return
	}

	summary, err := bot.QueryNvidiaLLM("Ringkaskan percakapan CS berikut dalam 2 kalimat singkat yang padat dan jelas untuk agen CS:\n\n"+chatText, "")
	if err != nil || summary == "" {
		summary = "Percakapan pelanggan membutuhkan bantuan CS mengenai layanan dan informasi produk."
	}
	writeJSON(w, http.StatusOK, map[string]string{"summary": summary})
}

func (h *Handler) handleAIPolish(w http.ResponseWriter, r *http.Request) {
	var req aiTextRequest
	if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.Text) == "" {
		writeError(w, http.StatusBadRequest, "text is required")
		return
	}
	polished, err := bot.QueryNvidiaLLM("Tolong ubah balasan CS berikut menjadi lebih profesional, ramah, dan sopan tanpa merubah inti maksudnya. Berikan LANGSUNG teks hasil polisnya tanpa pengantar:\n\n"+req.Text, "")
	if err != nil || polished == "" {
		polished = req.Text
	}
	writeJSON(w, http.StatusOK, map[string]string{"polished": polished})
}

func (h *Handler) handleListModels(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"activeModel": bot.DefaultNvidiaModel,
		"models":      bot.AvailableNvidiaModels,
	})
}

type waWebhookPayload struct {
	Phone    string `json:"phone"`
	Name     string `json:"name"`
	Message  string `json:"message"`
	ImageURL string `json:"imageUrl,omitempty"`
}

func (h *Handler) handleWAWebhook(w http.ResponseWriter, r *http.Request) {
	// 0. Security Verification: Validate Shared Webhook Secret Header
	if h.webhookSecret != "" {
		secret := r.Header.Get("X-Webhook-Secret")
		if secret != h.webhookSecret {
			log.Printf("[SECURITY WARNING] Unauthorized WA Webhook attempt from IP %s", r.RemoteAddr)
			writeError(w, http.StatusUnauthorized, "unauthorized webhook request")
			return
		}
	}

	var payload waWebhookPayload
	if err := decodeJSON(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json payload")
		return
	}

	phone := strings.TrimSpace(payload.Phone)
	if phone == "" {
		writeError(w, http.StatusBadRequest, "phone is required")
		return
	}
	messageText := strings.TrimSpace(payload.Message)
	imageURL := strings.TrimSpace(payload.ImageURL)
	if messageText == "" && imageURL == "" {
		writeJSON(w, http.StatusOK, map[string]string{"status": "empty_message_ignored"})
		return
	}

	// Cap message text length to 4096 characters to prevent payload flooding
	if len(messageText) > 4096 {
		messageText = messageText[:4096]
	}

	senderName := strings.TrimSpace(payload.Name)
	if senderName == "" {
		senderName = "WA User (" + phone + ")"
	}

	// 1. Get or Create User for this phone number
	userEmail := phone + "@whatsapp.user"
	user, err := h.store.GetUserByEmail(userEmail)
	if err != nil {
		u, err := h.store.CreateUser(senderName, userEmail)
		if err != nil {
			log.Printf("[WA WEBHOOK] Failed to create user: %v", err)
			writeError(w, http.StatusInternalServerError, "failed to create user")
			return
		}
		user = u
	}

	// 2. Get or Create Conversation for this User
	conv, err := h.store.GetLatestConversationForUser(user.ID)
	if err != nil {
		c, err := h.store.CreateConversation(user.ID)
		if err != nil {
			log.Printf("[WA WEBHOOK] Failed to create conversation: %v", err)
			writeError(w, http.StatusInternalServerError, "failed to create conversation")
			return
		}
		conv = c
	}

	// 3. Check for CSAT Rating response when conversation is Resolved
	if conv.Status == models.StatusResolved {
		rating := 0
		switch messageText {
		case "1":
			rating = 1
		case "2":
			rating = 2
		case "3":
			rating = 3
		case "4":
			rating = 4
		case "5":
			rating = 5
		}

		if rating > 0 {
			_, _ = h.store.SubmitCSAT(conv.ID, rating, messageText)

			// Persist CSAT thanks message
			thanksMsg, _ := h.store.AddMessage(models.Message{
				ConversationID: conv.ID,
				SenderType:     models.SenderBot,
				SenderID:       "bot",
				MessageType:    models.MessageText,
				Payload:        map[string]interface{}{"text": bot.CSATThanksText()},
			})

			// Broadcast CSAT update to WebSocket
			if h.hub != nil {
				h.hub.Broadcast(conv.ID, models.WSMessage{
					Type:           models.WSTypeCSAT,
					ConversationID: conv.ID,
					Payload:        mustJSON(map[string]interface{}{"rating": rating, "message": thanksMsg}),
				})
			}

			// Send CSAT thanks response via WhatsApp
			if h.waClient != nil {
				go func() {
					_ = h.waClient.SendMessage(phone, bot.CSATThanksText())
				}()
			}
			writeJSON(w, http.StatusOK, map[string]interface{}{
				"status":         "csat_handled",
				"conversationId": conv.ID,
				"rating":         rating,
			})
			return
		}
	}

	// 4. Persist incoming WhatsApp message from user (Text or Image)
	msgType := models.MessageText
	msgPayload := map[string]interface{}{"text": messageText}
	if imageURL != "" {
		msgType = models.MessageImage
		msgPayload["url"] = imageURL
	}

	userMsg, err := h.store.AddMessage(models.Message{
		ConversationID: conv.ID,
		SenderType:     models.SenderUser,
		SenderID:       user.ID,
		MessageType:    msgType,
		Payload:        msgPayload,
	})
	if err != nil {
		log.Printf("[WA WEBHOOK] Failed to add user message: %v", err)
	}

	// Broadcast incoming message to connected agents via WebSocket
	if h.hub != nil {
		h.hub.Broadcast(conv.ID, models.WSMessage{
			Type:           models.WSTypeMessage,
			ConversationID: conv.ID,
			Payload:        mustJSON(userMsg),
		})
		h.hub.BroadcastAll(models.WSMessage{
			Type:           models.WSTypeMessage,
			ConversationID: conv.ID,
			Payload:        mustJSON(userMsg),
		})
	}

	// 4. Bot Handling vs Human Agent Handling (Bot ONLY responds when status is bot_active)
	if conv.Status == models.StatusBotActive {
		reply := bot.ProcessWAMenu(messageText)

		if reply.Handoff {
			// Update conversation status to queued (waiting for human agent)
			_, _ = h.store.UpdateStatus(conv.ID, models.StatusQueued)

			// Broadcast handoff requested to WebSocket clients
			if h.hub != nil {
				h.hub.BroadcastAll(models.WSMessage{
					Type:           models.WSTypeHandoff,
					ConversationID: conv.ID,
					Payload:        mustJSON(map[string]string{"status": models.StatusQueued}),
				})
			}
		}

		// Persist Bot reply message
		botMsg, _ := h.store.AddMessage(models.Message{
			ConversationID: conv.ID,
			SenderType:     models.SenderBot,
			SenderID:       "bot",
			MessageType:    models.MessageText,
			Payload:        map[string]interface{}{"text": reply.Text},
		})

		// Broadcast Bot reply message via WebSocket
		if h.hub != nil {
			h.hub.Broadcast(conv.ID, models.WSMessage{
				Type:           models.WSTypeMessage,
				ConversationID: conv.ID,
				Payload:        mustJSON(botMsg),
			})
		}

		// Send Bot reply back to WhatsApp via WA Gateway Client
		if h.waClient != nil {
			go func() {
				if err := h.waClient.SendMessage(phone, reply.Text); err != nil {
					log.Printf("[WA WEBHOOK] Failed to send outbound WA message: %v", err)
				}
			}()
		}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":         "success",
		"conversationId": conv.ID,
	})
}

func mustJSON(v interface{}) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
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

func decodeJSON(r *http.Request, v interface{}) error {
	return json.NewDecoder(r.Body).Decode(v)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("http: failed to encode response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
