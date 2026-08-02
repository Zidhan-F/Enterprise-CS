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
	"strings"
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
	GetUser(id string) (models.User, error)
	GetUserByEmail(email string) (models.User, error)

	CreateConversation(userID string) (models.Conversation, error)
	GetConversation(id string) (models.Conversation, error)
	GetLatestConversationForUser(userID string) (models.Conversation, error)
	ListConversations() ([]models.Conversation, error)
	AssignAgent(convID, agentID string) (models.Conversation, error)
	UpdateStatus(convID, status string) (models.Conversation, error)
	HandoffTicket(convID, category, priority, subject string) (models.Conversation, error)
	DeleteConversation(convID string) error

	AddMessage(msg models.Message) (models.Message, error)
	GetMessages(convID string) ([]models.Message, error)

	ListAgents() ([]models.Agent, error)
	SetAgentOnline(agentID string, online bool) (models.Agent, error)
	CreateAgent(name, department, username, password string) (models.Agent, error)
	UpdateAgent(id, name, department string) (models.Agent, error)
	DeleteAgent(id string) error

	// CSAT & Analytics
	SubmitCSAT(convID string, rating int, feedback string) (models.Conversation, error)
	ListSnippets() ([]models.Snippet, error)
	CreateSnippet(shortcut, title, content string) (models.Snippet, error)
	UpdateSnippet(id, shortcut, title, content string) (models.Snippet, error)
	DeleteSnippet(id string) error
	GetAnalytics() (map[string]interface{}, error)

	// Auth account methods.
	CreateAuthAccount(account models.AuthAccount) (models.AuthAccount, error)
	GetAuthAccount(username string) (models.AuthAccount, error)

	// Audit Trail Log
	ListAuditLogs() ([]models.AuditLog, error)
	RecordAuditLog(action, actorName, role, details string) error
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
	snippets     map[string]models.Snippet
	auditLogs    []models.AuditLog
}

// NewMemoryStore creates a MemoryStore and seeds default agent and auth
// accounts so the system works out of the box.
func NewMemoryStore() *MemoryStore {
	s := &MemoryStore{
		users:         make(map[string]models.User),
		agents:        make(map[string]models.Agent),
		conversations: make(map[string]models.Conversation),
		messages:      make(map[string][]models.Message),
		authAccounts:  make(map[string]models.AuthAccount),
		snippets:      make(map[string]models.Snippet),
	}

	// Seed default canned snippets
	defaultSnippets := []models.Snippet{
		{ID: "1", Shortcut: "/salam", Title: "Salam Pembuka CS", Content: "Halo! Terima kasih telah menghubungi Dayantra Customer Support. Ada yang bisa saya bantu?"},
		{ID: "2", Shortcut: "/jam", Title: "Jam Operasional", Content: "Jam operasional kami adalah Senin - Jumat pukul 09:00 - 17:00 WIB."},
		{ID: "3", Shortcut: "/harga", Title: "Informasi Paket & Biaya", Content: "Paket Dayantra OS:\n- Mingguan: Rp 150.000\n- Bulanan: Rp 450.000\n- Tahunan: Rp 4.500.000 (Hemat 2 bulan)"},
		{ID: "4", Shortcut: "/lokasi", Title: "Alamat Kantor", Content: "Kantor pusat kami berlokasi di Jl. Sudirman No. 1, Jakarta Pusat."},
		{ID: "5", Shortcut: "/refund", Title: "Kebijakan Refund", Content: "Pengajuan garansi pengembalian dana berlaku 14 hari sejak pembelian dengan bukti transaksi sah."},
	}
	for _, snip := range defaultSnippets {
		s.snippets[snip.ID] = snip
	}

	// Seed CS agent.
	agentID := NewID()
	agentObj := models.Agent{
		ID:         agentID,
		Name:       "CS Agent",
		Department: "Customer Support",
		IsOnline:   true,
	}
	s.agents[agentObj.ID] = agentObj

	// Seed customer user.
	customerID := NewID()
	customerUser := models.User{
		ID:        customerID,
		Name:      "Customer",
		Email:     "customer@dayantra.com",
		CreatedAt: time.Now().UTC(),
	}
	s.users[customerUser.ID] = customerUser

	// Seed auth accounts: admin/admin123, agent/agent123, customer/customer123.
	s.authAccounts["admin"] = models.AuthAccount{
		ID:           NewID(),
		Username:     "admin",
		PasswordHash: HashPassword("admin123"),
		Role:         "admin",
		EntityID:     agentID,
		Name:         "Super Admin CS",
	}
	s.authAccounts["agent"] = models.AuthAccount{
		ID:           NewID(),
		Username:     "agent",
		PasswordHash: HashPassword("agent123"),
		Role:         "agent",
		EntityID:     agentID,
		Name:         "CS Agent",
	}
	s.authAccounts["customer"] = models.AuthAccount{
		ID:           NewID(),
		Username:     "customer",
		PasswordHash: HashPassword("customer123"),
		Role:         "customer",
		EntityID:     customerID,
		Name:         "Customer",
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

// GetUser returns a user by ID.
func (s *MemoryStore) GetUser(id string) (models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	u, ok := s.users[id]
	if !ok {
		return models.User{}, ErrNotFound
	}
	return u, nil
}

// GetUserByEmail returns a user by email address.
func (s *MemoryStore) GetUserByEmail(email string) (models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, u := range s.users {
		if strings.EqualFold(u.Email, email) {
			return u, nil
		}
	}
	return models.User{}, ErrNotFound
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

// GetLatestConversationForUser returns the most recently created conversation for a given userID.
func (s *MemoryStore) GetLatestConversationForUser(userID string) (models.Conversation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var latest models.Conversation
	found := false
	for _, c := range s.conversations {
		if c.UserID == userID {
			if !found || c.CreatedAt.After(latest.CreatedAt) {
				latest = c
				found = true
			}
		}
	}
	if !found {
		return models.Conversation{}, ErrNotFound
	}
	return latest, nil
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

// HandoffTicket updates status to queued and sets ticketing category, priority, and subject.
func (s *MemoryStore) HandoffTicket(convID, category, priority, subject string) (models.Conversation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	c, ok := s.conversations[convID]
	if !ok {
		return models.Conversation{}, ErrNotFound
	}
	c.Status = models.StatusQueued
	if category != "" {
		c.Category = category
	}
	if priority != "" {
		c.Priority = priority
	}
	if subject != "" {
		c.Subject = subject
	}
	c.UpdatedAt = time.Now().UTC()
	s.conversations[convID] = c
	return c, nil
}

// DeleteConversation removes a conversation and its messages.
func (s *MemoryStore) DeleteConversation(convID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.conversations[convID]; !ok {
		return ErrNotFound
	}
	delete(s.conversations, convID)
	delete(s.messages, convID)
	return nil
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

	// Touch the conversation's UpdatedAt timestamp & auto-tag sentiment.
	if c, ok := s.conversations[msg.ConversationID]; ok {
		c.UpdatedAt = msg.CreatedAt
		if msg.SenderType == models.SenderUser {
			if textVal, textOk := msg.Payload["text"].(string); textOk {
				lower := strings.ToLower(textVal)
				if containsAny(lower, []string{"kecewa", "marah", "jelek", "buruk", "parah", "rugi", "bohong"}) {
					c.Sentiment = "frustrated"
				} else if containsAny(lower, []string{"urgent", "batal", "rusak", "error", "gagal", "tolong", "darurat"}) {
					c.Sentiment = "urgent"
				} else if containsAny(lower, []string{"terima kasih", "makasih", "bagus", "mantap", "keren", "suka", "love"}) {
					c.Sentiment = "positive"
				} else if c.Sentiment == "" {
					c.Sentiment = "neutral"
				}
			}
		}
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

// CreateAgent adds a new agent and corresponding auth account.
func (s *MemoryStore) CreateAgent(name, department, username, password string) (models.Agent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.authAccounts[username]; exists {
		return models.Agent{}, ErrDuplicateUsername
	}

	agentID := NewID()
	agentObj := models.Agent{
		ID:         agentID,
		Name:       name,
		Department: department,
		IsOnline:   true,
	}
	s.agents[agentID] = agentObj

	s.authAccounts[username] = models.AuthAccount{
		ID:           NewID(),
		Username:     username,
		PasswordHash: HashPassword(password),
		Role:         "agent",
		EntityID:     agentID,
		Name:         name,
	}
	return agentObj, nil
}

// UpdateAgent edits an existing agent's name and department.
func (s *MemoryStore) UpdateAgent(id, name, department string) (models.Agent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	a, ok := s.agents[id]
	if !ok {
		return models.Agent{}, ErrNotFound
	}
	if strings.TrimSpace(name) != "" {
		a.Name = name
	}
	if strings.TrimSpace(department) != "" {
		a.Department = department
	}
	s.agents[id] = a

	// Also update Name in authAccounts
	for username, acc := range s.authAccounts {
		if acc.EntityID == id {
			acc.Name = a.Name
			s.authAccounts[username] = acc
		}
	}
	return a, nil
}

// DeleteAgent removes an agent and their auth account.
func (s *MemoryStore) DeleteAgent(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.agents, id)
	for username, acc := range s.authAccounts {
		if acc.EntityID == id {
			delete(s.authAccounts, username)
		}
	}
	return nil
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

// SubmitCSAT stores customer feedback rating for a conversation.
func (s *MemoryStore) SubmitCSAT(convID string, rating int, feedback string) (models.Conversation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	c, ok := s.conversations[convID]
	if !ok {
		return models.Conversation{}, ErrNotFound
	}
	c.Rating = rating
	c.Feedback = feedback
	now := time.Now().UTC()
	c.RatedAt = &now
	c.UpdatedAt = now
	s.conversations[convID] = c
	return c, nil
}

// ListSnippets returns all canned response shortcuts for agents.
func (s *MemoryStore) ListSnippets() ([]models.Snippet, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]models.Snippet, 0, len(s.snippets))
	for _, snip := range s.snippets {
		out = append(out, snip)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Shortcut < out[j].Shortcut })
	return out, nil
}

func (s *MemoryStore) CreateSnippet(shortcut, title, content string) (models.Snippet, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := NewID()
	if !strings.HasPrefix(shortcut, "/") {
		shortcut = "/" + shortcut
	}
	snip := models.Snippet{
		ID:       id,
		Shortcut: shortcut,
		Title:    title,
		Content:  content,
	}
	s.snippets[id] = snip
	return snip, nil
}

func (s *MemoryStore) UpdateSnippet(id, shortcut, title, content string) (models.Snippet, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	snip, ok := s.snippets[id]
	if !ok {
		return models.Snippet{}, ErrNotFound
	}
	if strings.TrimSpace(shortcut) != "" {
		if !strings.HasPrefix(shortcut, "/") {
			shortcut = "/" + shortcut
		}
		snip.Shortcut = shortcut
	}
	if strings.TrimSpace(title) != "" {
		snip.Title = title
	}
	if strings.TrimSpace(content) != "" {
		snip.Content = content
	}
	s.snippets[id] = snip
	return snip, nil
}

func (s *MemoryStore) DeleteSnippet(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.snippets, id)
	return nil
}

// GetAnalytics returns real-time performance indicators and CSAT stats.
func (s *MemoryStore) GetAnalytics() (map[string]interface{}, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var totalConvs, totalRatings, sumRatings int
	statusCounts := map[string]int{
		models.StatusBotActive:   0,
		models.StatusQueued:      0,
		models.StatusAgentActive: 0,
		models.StatusResolved:    0,
	}
	ratingBreakdown := map[int]int{1: 0, 2: 0, 3: 0, 4: 0, 5: 0}

	for _, c := range s.conversations {
		totalConvs++
		statusCounts[c.Status]++
		if c.Rating >= 1 && c.Rating <= 5 {
			totalRatings++
			sumRatings += c.Rating
			ratingBreakdown[c.Rating]++
		}
	}

	avgRating := 0.0
	if totalRatings > 0 {
		avgRating = float64(sumRatings) / float64(totalRatings)
	}

	return map[string]interface{}{
		"totalConversations": totalConvs,
		"statusBreakdown":    statusCounts,
		"csat": map[string]interface{}{
			"averageRating":   avgRating,
			"totalRatings":    totalRatings,
			"ratingBreakdown": ratingBreakdown,
		},
	}, nil
}

func (s *MemoryStore) ListAuditLogs() ([]models.AuditLog, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]models.AuditLog, len(s.auditLogs))
	copy(out, s.auditLogs)
	// Newest first
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (s *MemoryStore) RecordAuditLog(action, actorName, role, details string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	logItem := models.AuditLog{
		ID:        NewID(),
		Action:    action,
		ActorName: actorName,
		Role:      role,
		Details:   details,
		CreatedAt: time.Now().UTC(),
	}
	s.auditLogs = append(s.auditLogs, logItem)
	return nil
}

func containsAny(s string, subs []string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}





