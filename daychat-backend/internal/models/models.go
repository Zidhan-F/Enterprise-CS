// Package models defines the core domain entities for the DAYChat CS platform.
// The struct definitions mirror the database schema documented in Database Scheme.md
// (tables: users, agents, conversations, messages). While storage is currently
// in-memory, these types map 1:1 to future PostgreSQL rows.
package models

import (
	"encoding/json"
	"time"
)

// User represents a customer who initiates a conversation.
// Maps to the "users" table.
type User struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
}

// Agent represents a human customer-service agent.
// Maps to the "agents" table.
type Agent struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Department string `json:"department"`
	IsOnline   bool   `json:"isOnline"`
}

// AuthAccount stores login credentials for both customers and agents.
// Role determines which entity (User or Agent) the account maps to.
type AuthAccount struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"` // never sent to clients
	Role         string `json:"role"`     // "customer" or "agent"
	EntityID     string `json:"entityId"` // maps to User.ID or Agent.ID
	Name         string `json:"name"`
}

// Conversation status constants. Status must be one of these values.
const (
	StatusBotActive   = "bot_active"
	StatusQueued      = "queued"
	StatusAgentActive = "agent_active"
	StatusResolved    = "resolved"
)

// Conversation represents a chat thread between a user, the bot, and (optionally)
// an agent. Maps to the "conversations" table.
type Conversation struct {
	ID        string     `json:"id"`
	UserID    string     `json:"userId"`
	AgentID   string     `json:"agentId,omitempty"`
	Status    string     `json:"status"` // bot_active | queued | agent_active | resolved
	Rating    int        `json:"rating,omitempty"`
	Feedback  string     `json:"feedback,omitempty"`
	RatedAt   *time.Time `json:"ratedAt,omitempty"`
	Sentiment string     `json:"sentiment,omitempty"` // positive | neutral | frustrated | urgent
	Category  string     `json:"category,omitempty"`  // Teknis | Tagihan | Umum | Komplain
	Priority  string     `json:"priority,omitempty"`  // high | medium | low
	Subject   string     `json:"subject,omitempty"`   // Ticket subject / description
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
}

// Sender type constants for Message.SenderType.
const (
	SenderUser  = "user"
	SenderAgent = "agent"
	SenderBot   = "bot"
)

// Message type constants for Message.MessageType.
const (
	MessageText  = "text"
	MessageImage = "image"
)

// Message represents a single chat message. Maps to the "messages" table.
// Payload is a flexible map: for text messages it holds {"text": "..."},
// for image messages it holds {"url": "/uploads/<name>"}.
type Message struct {
	ID             string                 `json:"id"`
	ConversationID string                 `json:"conversationId"`
	SenderType     string                 `json:"senderType"` // user | agent | bot
	SenderID       string                 `json:"senderId"`
	MessageType    string                 `json:"messageType"` // text | image
	IsInternal     bool                   `json:"isInternal,omitempty"`
	Payload        map[string]interface{} `json:"payload"`
	CreatedAt      time.Time              `json:"createdAt"`
}

// Snippet represents a canned shortcut response for agents.
type Snippet struct {
	ID       string `json:"id"`
	Shortcut string `json:"shortcut"`
	Title    string `json:"title"`
	Content  string `json:"content"`
}

// AuditLog represents an enterprise audit event.
type AuditLog struct {
	ID        string    `json:"id"`
	Action    string    `json:"action"`
	ActorName string    `json:"actorName"`
	Role      string    `json:"role"`
	Details   string    `json:"details"`
	CreatedAt time.Time `json:"createdAt"`
}

// WebSocket frame type constants.
const (
	WSTypeInit               = "init"
	WSTypeMessage            = "message"
	WSTypeBotMessage         = "bot_message"
	WSTypeHandoff            = "handoff"
	WSTypeAgentJoined        = "agent_joined"
	WSTypeConversationUpdate = "conversation_update"
	WSTypeHistory            = "history"
	WSTypeCSAT               = "csat_rating"
	WSTypeInternalNote       = "internal_note"
	WSTypeError              = "error"
)

// WSMessage is the envelope for every websocket frame exchanged between the
// server and clients. Payload is left as raw JSON so each frame type can carry
// its own shape and be decoded lazily.
type WSMessage struct {
	Type           string          `json:"type"`
	ConversationID string          `json:"conversationId,omitempty"`
	Payload        json.RawMessage `json:"payload,omitempty"`
}

