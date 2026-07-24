// Package store defines the persistence abstraction for DAYChat CS and provides
// an in-memory, thread-safe implementation used for local development.
package store

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"daychat-cs/internal/models"
)

// ErrNotFound is returned when a requested entity does not exist.
var ErrNotFound = errors.New("not found")

// ErrDuplicateUsername is returned when a username already exists.
var ErrDuplicateUsername = errors.New("username already exists")

// ErrInvalidCredentials is returned when login credentials are wrong.
var ErrInvalidCredentials = errors.New("invalid username or password")

// Store is the persistence interface for the platform. The rest of the
// application depends only on this interface, so swapping the in-memory
// implementation for a PostgreSQL-backed one requires no changes to callers.
type Store interface {
	CreateUser(name, email string) (models.User, error)

	CreateConversation(userID string) (models.Conversation, error)
	GetConversation(id string) (models.Conversation, error)
	ListConversations() ([]models.Conversation, error)
	AssignAgent(convID, agentID string) (models.Conversation, error)
	UpdateStatus(convID, status string) (models.Conversation, error)

	AddMessage(msg models.Message) (models.Message, error)
	GetMessages(convID string) ([]models.Message, error)

	ListAgents() ([]models.Agent, error)
	SetAgentOnline(agentID string, online bool) (models.Agent, error)

	// Auth account methods.
	CreateAuthAccount(account models.AuthAccount) (models.AuthAccount, error)
	GetAuthAccount(username string) (models.AuthAccount, error)
}

// NewID returns a random 16-byte hex identifier. This is a lightweight,
// dependency-free replacement for a UUID library. It is sufficiently unique
// for development and can be swapped for a real UUID/ULID in production.
func NewID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		// Extremely unlikely; fall back to a timestamp-based value.
		return hex.EncodeToString([]byte(time.Now().Format("20060102150405.000000000")))
	}
	return hex.EncodeToString(b)
}

// HashPassword creates a SHA-256 hash of the password. In production, use bcrypt
// or argon2. SHA-256 is used here to avoid adding external dependencies.
func HashPassword(password string) string {
	h := sha256.Sum256([]byte(password))
	return hex.EncodeToString(h[:])
}

// CheckPassword verifies a password against its hash.
func CheckPassword(password, hash string) bool {
	return HashPassword(password) == hash
}

// MemoryStore is an in-memory implementation of Store protected by a RWMutex.
//
// TODO: replace MemoryStore with PostgreSQL repository (see TSD.md)
type MemoryStore struct {
	mu            sync.RWMutex
	users         map[string]models.User
	agents        map[string]models.Agent
	conversations map[string]models.Conversation
	// messages indexed by conversation ID, preserving insertion order.
	messages     map[string][]models.Message
	authAccounts map[string]models.AuthAccount // keyed by username
}

// NewMemoryStore creates a MemoryStore and seeds one demo agent and demo auth
// accounts so the system works out of the box.
func NewMemoryStore() *MemoryStore {
	s := &MemoryStore{
		users:         make(map[string]models.User),
		agents:        make(map[string]models.Agent),
		conversations: make(map[string]models.Conversation),
		messages:      make(map[string][]models.Message),
		authAccounts:  make(map[string]models.AuthAccount),
	}

	// Seed demo agent.
	agentID := NewID()
	demo := models.Agent{
		ID:         agentID,
		Name:       "Demo Agent",
		Department: "Customer Support",
		IsOnline:   true,
	}
	s.agents[demo.ID] = demo

	// Seed demo customer user.
	customerID := NewID()
	customerUser := models.User{
		ID:        customerID,
		Name:      "Demo Customer",
		Email:     "customer@daychat.com",
		CreatedAt: time.Now().UTC(),
	}
	s.users[customerUser.ID] = customerUser

	// Seed auth accounts: agent/agent123 and customer/customer123.
	s.authAccounts["agent"] = models.AuthAccount{
		ID:           NewID(),
		Username:     "agent",
		PasswordHash: HashPassword("agent123"),
		Role:         "agent",
		EntityID:     agentID,
		Name:         "Demo Agent",
	}
	s.authAccounts["customer"] = models.AuthAccount{
		ID:           NewID(),
		Username:     "customer",
		PasswordHash: HashPassword("customer123"),
		Role:         "customer",
		EntityID:     customerID,
		Name:         "Demo Customer",
	}

	return s
}

// CreateUser creates and stores a new user.
func (s *MemoryStore) CreateUser(name, email string) (models.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	u := models.User{
		ID:        NewID(),
		Name:      name,
		Email:     email,
		CreatedAt: time.Now().UTC(),
	}
	s.users[u.ID] = u
	return u, nil
}

// CreateConversation creates a new conversation in bot_active state.
func (s *MemoryStore) CreateConversation(userID string) (models.Conversation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	c := models.Conversation{
		ID:        NewID(),
		UserID:    userID,
		Status:    models.StatusBotActive,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.conversations[c.ID] = c
	return c, nil
}

// GetConversation returns a conversation by ID.
func (s *MemoryStore) GetConversation(id string) (models.Conversation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	c, ok := s.conversations[id]
	if !ok {
		return models.Conversation{}, ErrNotFound
	}
	return c, nil
}

// ListConversations returns all conversations, newest first.
func (s *MemoryStore) ListConversations() ([]models.Conversation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]models.Conversation, 0, len(s.conversations))
	for _, c := range s.conversations {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out, nil
}

// AssignAgent assigns an agent to a conversation and marks it agent_active.
func (s *MemoryStore) AssignAgent(convID, agentID string) (models.Conversation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	c, ok := s.conversations[convID]
	if !ok {
		return models.Conversation{}, ErrNotFound
	}
	if _, ok := s.agents[agentID]; !ok {
		return models.Conversation{}, ErrNotFound
	}
	c.AgentID = agentID
	c.Status = models.StatusAgentActive
	c.UpdatedAt = time.Now().UTC()
	s.conversations[convID] = c
	return c, nil
}

// UpdateStatus updates a conversation's status.
func (s *MemoryStore) UpdateStatus(convID, status string) (models.Conversation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	c, ok := s.conversations[convID]
	if !ok {
		return models.Conversation{}, ErrNotFound
	}
	c.Status = status
	c.UpdatedAt = time.Now().UTC()
	s.conversations[convID] = c
	return c, nil
}

// AddMessage appends a message to a conversation. If the message has no ID or
// timestamp, they are generated here.
func (s *MemoryStore) AddMessage(msg models.Message) (models.Message, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.conversations[msg.ConversationID]; !ok {
		return models.Message{}, ErrNotFound
	}
	if msg.ID == "" {
		msg.ID = NewID()
	}
	if msg.CreatedAt.IsZero() {
		msg.CreatedAt = time.Now().UTC()
	}
	s.messages[msg.ConversationID] = append(s.messages[msg.ConversationID], msg)

	// Touch the conversation's UpdatedAt timestamp.
	if c, ok := s.conversations[msg.ConversationID]; ok {
		c.UpdatedAt = msg.CreatedAt
		s.conversations[msg.ConversationID] = c
	}
	return msg, nil
}

// GetMessages returns all messages for a conversation in insertion order.
func (s *MemoryStore) GetMessages(convID string) ([]models.Message, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, ok := s.conversations[convID]; !ok {
		return nil, ErrNotFound
	}
	msgs := s.messages[convID]
	out := make([]models.Message, len(msgs))
	copy(out, msgs)
	return out, nil
}

// ListAgents returns all agents.
func (s *MemoryStore) ListAgents() ([]models.Agent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]models.Agent, 0, len(s.agents))
	for _, a := range s.agents {
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// SetAgentOnline updates an agent's online status.
func (s *MemoryStore) SetAgentOnline(agentID string, online bool) (models.Agent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	a, ok := s.agents[agentID]
	if !ok {
		return models.Agent{}, ErrNotFound
	}
	a.IsOnline = online
	s.agents[agentID] = a
	return a, nil
}

// CreateAuthAccount creates a new auth account.
func (s *MemoryStore) CreateAuthAccount(account models.AuthAccount) (models.AuthAccount, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.authAccounts[account.Username]; exists {
		return models.AuthAccount{}, ErrDuplicateUsername
	}
	if account.ID == "" {
		account.ID = NewID()
	}
	s.authAccounts[account.Username] = account
	return account, nil
}

// GetAuthAccount retrieves an auth account by username.
func (s *MemoryStore) GetAuthAccount(username string) (models.AuthAccount, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	acct, ok := s.authAccounts[username]
	if !ok {
		return models.AuthAccount{}, fmt.Errorf("account %q: %w", username, ErrNotFound)
	}
	return acct, nil
}





