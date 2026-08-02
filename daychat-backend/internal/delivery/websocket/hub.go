// Package websocket implements the real-time delivery layer for DAYChat CS.
// The Hub tracks connected clients grouped by conversation and fans out
// messages to every participant of a conversation.
package websocket

import (
	"encoding/json"
	"log"
	"sync"

	"daychat-cs/internal/models"
)

// Hub maintains the set of active clients and routes broadcasts by
// conversation ID. All state mutation happens inside the Run() goroutine via
// channels, so the internal maps require no additional locking for
// register/unregister; a mutex still guards conversation membership reads used
// by Broadcast from arbitrary goroutines.
type Hub struct {
	// clients maps a conversation ID to the set of clients subscribed to it.
	clients map[string]map[*Client]bool
	mu      sync.RWMutex

	register   chan *Client
	unregister chan *Client
}

// NewHub constructs an empty Hub.
func NewHub() *Hub {
	return &Hub{
		clients:    make(map[string]map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

// Run processes register/unregister events. Call it once in its own goroutine.
func (h *Hub) Run() {
	for {
		select {
		case c := <-h.register:
			h.add(c)
			log.Printf("ws: client registered (role=%s conversation=%s)", c.role, c.conversationID)
		case c := <-h.unregister:
			h.remove(c)
			log.Printf("ws: client unregistered (role=%s conversation=%s)", c.role, c.conversationID)
		}
	}
}

// add subscribes a client to its conversation.
func (h *Hub) add(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if c.conversationID == "" {
		return
	}
	if h.clients[c.conversationID] == nil {
		h.clients[c.conversationID] = make(map[*Client]bool)
	}
	h.clients[c.conversationID][c] = true
}

// remove unsubscribes a client and closes its send channel.
func (h *Hub) remove(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if set, ok := h.clients[c.conversationID]; ok {
		if _, ok := set[c]; ok {
			delete(set, c)
			close(c.send)
		}
		if len(set) == 0 {
			delete(h.clients, c.conversationID)
		}
	}
}

// Subscribe moves a client into a conversation group. It is used when a client
// attaches to a conversation after the initial connection (for example when a
// customer's conversation is created lazily after the init frame).
func (h *Hub) Subscribe(c *Client, conversationID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	// Detach from any previous group.
	if c.conversationID != "" {
		if set, ok := h.clients[c.conversationID]; ok {
			delete(set, c)
			if len(set) == 0 {
				delete(h.clients, c.conversationID)
			}
		}
	}
	c.conversationID = conversationID
	if h.clients[conversationID] == nil {
		h.clients[conversationID] = make(map[*Client]bool)
	}
	h.clients[conversationID][c] = true
}

// Broadcast sends a frame to every client subscribed to convID. Slow clients
// whose send buffer is full are dropped to avoid blocking the hub.
func (h *Hub) Broadcast(convID string, msg models.WSMessage) {
	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("ws: failed to marshal broadcast: %v", err)
		return
	}

	h.mu.RLock()
	set := h.clients[convID]
	// Copy the client references so we can release the lock before sending.
	targets := make([]*Client, 0, len(set))
	for c := range set {
		targets = append(targets, c)
	}
	h.mu.RUnlock()

	for _, c := range targets {
		select {
		case c.send <- data:
		default:
			// Buffer full: drop the client to keep the hub responsive.
			h.unregister <- c
		}
	}
}

// BroadcastAgentsOnly sends a frame ONLY to clients subscribed to convID whose role is "agent".
func (h *Hub) BroadcastAgentsOnly(convID string, msg models.WSMessage) {
	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("ws: failed to marshal broadcast: %v", err)
		return
	}

	h.mu.RLock()
	set := h.clients[convID]
	targets := make([]*Client, 0, len(set))
	for c := range set {
		if c.role == "agent" {
			targets = append(targets, c)
		}
	}
	h.mu.RUnlock()

	for _, c := range targets {
		select {
		case c.send <- data:
		default:
			h.unregister <- c
		}
	}
}

// BroadcastAll sends a frame to ALL connected clients across all conversations.
func (h *Hub) BroadcastAll(msg models.WSMessage) {
	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("ws: failed to marshal broadcast: %v", err)
		return
	}

	h.mu.RLock()
	var targets []*Client
	for _, set := range h.clients {
		for c := range set {
			targets = append(targets, c)
		}
	}
	h.mu.RUnlock()

	for _, c := range targets {
		select {
		case c.send <- data:
		default:
			h.unregister <- c
		}
	}
}

