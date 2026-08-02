package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"

	"daychat-cs/internal/bot"
	"daychat-cs/internal/models"
	"daychat-cs/internal/store"
	"daychat-cs/pkg/whatsapp"
	"strings"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 1 << 20 // 1 MB
	sendBuffer     = 256
)

// upgrader upgrades HTTP connections to websocket connections. CheckOrigin is
// permissive for development; tighten this to compare against the configured
// ALLOWED_ORIGIN before shipping to production.
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

// Client is a single websocket connection with an associated role and
// conversation subscription.
type Client struct {
	hub            *Hub
	conn           *websocket.Conn
	send           chan []byte
	store          store.Store
	waClient       *whatsapp.Client
	role           string // "customer" or "agent"
	conversationID string
	// userID/agentID identify the participant for message attribution.
	userID  string
	agentID string
	// botMisses tracks consecutive unmatched user messages for handoff logic.
	botMisses int
}

// initPayload is the shape of the payload for an "init" frame.
type initPayload struct {
	Role           string `json:"role"`
	ConversationID string `json:"conversationId,omitempty"`
	UserID         string `json:"userId,omitempty"`
	AgentID        string `json:"agentId,omitempty"`
}

// messagePayload is the shape of the payload for a "message" frame sent by a
// client. For text messages Text is set; for image messages MessageType is
// "image" and URL points at an uploaded file (see POST /api/upload).
type messagePayload struct {
	MessageType string `json:"messageType"` // "text" | "image"
	Text        string `json:"text,omitempty"`
	URL         string `json:"url,omitempty"`
	IsInternal  bool   `json:"isInternal,omitempty"`
}

// ServeWS upgrades an HTTP request to a websocket connection and starts the
// client pumps. Role and conversationId may be supplied as query params and/or
// via the init frame.
func ServeWS(hub *Hub, st store.Store, waClient *whatsapp.Client, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("ws: upgrade error: %v", err)
		return
	}

	c := &Client{
		hub:            hub,
		conn:           conn,
		send:           make(chan []byte, sendBuffer),
		store:          st,
		waClient:       waClient,
		role:           r.URL.Query().Get("role"),
		conversationID: r.URL.Query().Get("conversationId"),
	}
	if c.role == "" {
		c.role = "customer"
	}

	// Register immediately if we already know the conversation; otherwise the
	// client will subscribe after its init frame.
	if c.conversationID != "" {
		hub.register <- c
	}

	go c.writePump()
	go c.readPump()
}

// readPump reads frames from the connection, handling them until the peer
// disconnects.
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		_ = c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("ws: read error: %v", err)
			}
			return
		}

		var frame models.WSMessage
		if err := json.Unmarshal(data, &frame); err != nil {
			c.sendError("invalid frame: " + err.Error())
			continue
		}

		switch frame.Type {
		case models.WSTypeInit:
			c.handleInit(frame)
		case models.WSTypeMessage:
			c.handleMessage(frame)
		default:
			c.sendError("unsupported frame type: " + frame.Type)
		}
	}
}

// handleInit processes the client's init frame: it sets the role, attaches to
// (or creates) a conversation, and replies with conversation history.
func (c *Client) handleInit(frame models.WSMessage) {
	var p initPayload
	if len(frame.Payload) > 0 {
		if err := json.Unmarshal(frame.Payload, &p); err != nil {
			c.sendError("invalid init payload: " + err.Error())
			return
		}
	}
	if p.Role != "" {
		c.role = p.Role
	}
	c.userID = p.UserID
	c.agentID = p.AgentID

	convID := p.ConversationID
	if convID == "" {
		convID = frame.ConversationID
	}
	if convID == "" {
		convID = c.conversationID
	}

	// A customer without a conversation gets one created on the fly or attached to existing account.
	if convID == "" && c.role == "customer" {
		if c.userID != "" {
			if conv, err := c.store.GetLatestConversationForUser(c.userID); err == nil {
				convID = conv.ID
			}
		}
		if convID == "" {
			user, err := c.store.CreateUser("Guest", "")
			if err != nil {
				c.sendError("failed to create user: " + err.Error())
				return
			}
			conv, err := c.store.CreateConversation(user.ID)
			if err != nil {
				c.sendError("failed to create conversation: " + err.Error())
				return
			}
			c.userID = user.ID
			convID = conv.ID
		}
	}

	if convID == "" {
		c.sendError("conversationId is required for role " + c.role)
		return
	}

	c.hub.Subscribe(c, convID)

	// Send conversation history back to this client.
	c.sendHistory(convID)

	// If an agent joined, notify the conversation participants.
	if c.role == "agent" {
		c.hub.Broadcast(convID, models.WSMessage{
			Type:           models.WSTypeAgentJoined,
			ConversationID: convID,
			Payload:        mustJSON(map[string]string{"agentId": c.agentID}),
		})
	}
}

// handleMessage persists an incoming message, broadcasts it, and — when the
// conversation is bot_active and the sender is a customer — runs the bot.
func (c *Client) handleMessage(frame models.WSMessage) {
	convID := frame.ConversationID
	if convID == "" {
		convID = c.conversationID
	}
	if convID == "" {
		c.sendError("message missing conversationId")
		return
	}

	var p messagePayload
	if err := json.Unmarshal(frame.Payload, &p); err != nil {
		c.sendError("invalid message payload: " + err.Error())
		return
	}
	if p.MessageType == "" {
		p.MessageType = models.MessageText
	}

	senderType := models.SenderUser
	senderID := c.userID
	if c.role == "agent" {
		senderType = models.SenderAgent
		senderID = c.agentID
	}

	payload := map[string]interface{}{}
	switch p.MessageType {
	case models.MessageImage:
		payload["url"] = p.URL
	default:
		payload["text"] = p.Text
	}

	isInternal := p.IsInternal && c.role == "agent"

	msg, err := c.store.AddMessage(models.Message{
		ConversationID: convID,
		SenderType:     senderType,
		SenderID:       senderID,
		MessageType:    p.MessageType,
		IsInternal:     isInternal,
		Payload:        payload,
	})
	if err != nil {
		c.sendError("failed to persist message: " + err.Error())
		return
	}

	if isInternal {
		c.hub.BroadcastAgentsOnly(convID, models.WSMessage{
			Type:           models.WSTypeInternalNote,
			ConversationID: convID,
			Payload:        mustJSON(msg),
		})
		return
	}

	// Broadcast the original message to all participants.
	c.hub.Broadcast(convID, models.WSMessage{
		Type:           models.WSTypeMessage,
		ConversationID: convID,
		Payload:        mustJSON(msg),
	})

	// If message is sent by an Agent and conversation belongs to a WhatsApp user, forward to WA Gateway.
	if senderType == models.SenderAgent && c.waClient != nil && !isInternal {
		go func() {
			conv, err := c.store.GetConversation(convID)
			if err != nil {
				return
			}
			user, err := c.store.GetUser(conv.UserID)
			if err != nil {
				return
			}
			if strings.HasSuffix(user.Email, "@whatsapp.user") {
				phone := strings.TrimSuffix(user.Email, "@whatsapp.user")
				textMsg, _ := msg.Payload["text"].(string)
				imageURL, _ := msg.Payload["url"].(string)
				if textMsg != "" || imageURL != "" {
					if err := c.waClient.SendMessageMedia(phone, textMsg, imageURL); err != nil {
						log.Printf("[WA OUTBOUND] Failed to send agent message to WA: %v", err)
					}
				}
			}
		}()
	}

	// Bot handling: only for customer text messages in a bot_active conversation.
	if senderType != models.SenderUser {
		return
	}
	conv, err := c.store.GetConversation(convID)
	if err != nil {
		return
	}
	if (conv.Status != models.StatusBotActive && conv.Status != models.StatusQueued) || p.MessageType != models.MessageText {
		return
	}

	c.runBot(convID, p.Text)
}

// runBot invokes the bot, persists and broadcasts its reply, and performs a
// handoff when required.
func (c *Client) runBot(convID, userText string) {
	// Determine whether this is the first user message: exactly one message
	// (the one we just stored) means this was the opening message.
	msgs, _ := c.store.GetMessages(convID)
	userCount := 0
	for _, m := range msgs {
		if m.SenderType == models.SenderUser {
			userCount++
		}
	}
	isFirst := userCount <= 1

	reply := bot.Process(userText, isFirst, c.botMisses)

	// Track consecutive misses: a generic no-match reply (not first, not
	// handoff) increments the counter; anything else resets it.
	if !isFirst && !reply.Handoff && !isFAQMatch(reply.Text) {
		c.botMisses++
	} else {
		c.botMisses = 0
	}

	botMsg, err := c.store.AddMessage(models.Message{
		ConversationID: convID,
		SenderType:     models.SenderBot,
		SenderID:       "bot",
		MessageType:    models.MessageText,
		Payload:        map[string]interface{}{"text": reply.Text},
	})
	if err != nil {
		c.sendError("failed to persist bot message: " + err.Error())
		return
	}

	c.hub.Broadcast(convID, models.WSMessage{
		Type:           models.WSTypeBotMessage,
		ConversationID: convID,
		Payload:        mustJSON(botMsg),
	})

	if reply.Handoff {
		conv, err := c.store.UpdateStatus(convID, models.StatusQueued)
		if err != nil {
			c.sendError("failed to update status: " + err.Error())
			return
		}
		c.hub.Broadcast(convID, models.WSMessage{
			Type:           models.WSTypeHandoff,
			ConversationID: convID,
			Payload:        mustJSON(map[string]string{"status": conv.Status}),
		})
		c.hub.Broadcast(convID, models.WSMessage{
			Type:           models.WSTypeConversationUpdate,
			ConversationID: convID,
			Payload:        mustJSON(conv),
		})
	}
}

// isFAQMatch is a small helper: the two "no match" replies are the only ones we
// treat as misses. Everything else (greeting, FAQ answers) is a match.
func isFAQMatch(text string) bool {
	return !containsNoMatch(text)
}

func containsNoMatch(text string) bool {
	const marker = "belum"
	return len(text) >= len(marker) && (indexOf(text, marker) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// sendHistory sends the full message history for a conversation to this client.
func (c *Client) sendHistory(convID string) {
	msgs, err := c.store.GetMessages(convID)
	if err != nil {
		c.sendError("failed to load history: " + err.Error())
		return
	}
	if c.role != "agent" {
		filtered := make([]models.Message, 0, len(msgs))
		for _, m := range msgs {
			if !m.IsInternal {
				filtered = append(filtered, m)
			}
		}
		msgs = filtered
	}
	data, _ := json.Marshal(models.WSMessage{
		Type:           models.WSTypeHistory,
		ConversationID: convID,
		Payload:        mustJSON(msgs),
	})
	c.send <- data
}

// sendError sends an error frame to this client only.
func (c *Client) sendError(message string) {
	data, _ := json.Marshal(models.WSMessage{
		Type:    models.WSTypeError,
		Payload: mustJSON(map[string]string{"message": message}),
	})
	select {
	case c.send <- data:
	default:
	}
}

// writePump writes queued frames and periodic pings to the connection.
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case data, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// Hub closed the channel.
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, data); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// mustJSON marshals v to json.RawMessage, returning null on error.
func mustJSON(v interface{}) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		return json.RawMessage("null")
	}
	return b
}
