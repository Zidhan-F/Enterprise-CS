package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"daychat-cs/internal/models"

	_ "github.com/lib/pq"
)

// PostgresStore implements the Store interface using PostgreSQL database.
type PostgresStore struct {
	db *sql.DB
}

// NewPostgresStore connects to PostgreSQL, runs auto-migrations, and seeds default data.
func NewPostgresStore(dsn string) (*PostgresStore, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open postgres connection: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping postgres: %w", err)
	}

	ps := &PostgresStore{db: db}
	if err := ps.initSchema(); err != nil {
		return nil, fmt.Errorf("failed to init postgres schema: %w", err)
	}

	if err := ps.seedDefaults(); err != nil {
		log.Printf("[POSTGRES WARN] Failed to seed defaults: %v", err)
	}

	log.Println("[POSTGRES] Connected & Schema Initialized Successfully")
	return ps, nil
}

func (p *PostgresStore) initSchema() error {
	ddl := `
	CREATE TABLE IF NOT EXISTS users (
		id VARCHAR(64) PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		email VARCHAR(255) NOT NULL,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS auth_accounts (
		id VARCHAR(64) PRIMARY KEY,
		user_id VARCHAR(64) NOT NULL,
		username VARCHAR(128) UNIQUE NOT NULL,
		password_hash VARCHAR(255) NOT NULL,
		role VARCHAR(32) NOT NULL DEFAULT 'customer',
		name VARCHAR(255) DEFAULT ''
	);

	CREATE TABLE IF NOT EXISTS agents (
		id VARCHAR(64) PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		department VARCHAR(255) DEFAULT 'Customer Support',
		is_online BOOLEAN DEFAULT FALSE
	);

	CREATE TABLE IF NOT EXISTS conversations (
		id VARCHAR(64) PRIMARY KEY,
		user_id VARCHAR(64) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		agent_id VARCHAR(64) DEFAULT '',
		status VARCHAR(32) NOT NULL DEFAULT 'bot_active',
		sentiment VARCHAR(32) DEFAULT 'neutral',
		category VARCHAR(64) DEFAULT 'Umum',
		priority VARCHAR(32) DEFAULT 'medium',
		subject VARCHAR(255) DEFAULT '',
		rating INT DEFAULT 0,
		feedback TEXT DEFAULT '',
		rated_at TIMESTAMP WITH TIME ZONE,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);

	ALTER TABLE conversations ADD COLUMN IF NOT EXISTS category VARCHAR(64) DEFAULT 'Umum';
	ALTER TABLE conversations ADD COLUMN IF NOT EXISTS priority VARCHAR(32) DEFAULT 'medium';
	ALTER TABLE conversations ADD COLUMN IF NOT EXISTS subject VARCHAR(255) DEFAULT '';

	CREATE TABLE IF NOT EXISTS messages (
		id VARCHAR(64) PRIMARY KEY,
		conversation_id VARCHAR(64) NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
		sender_type VARCHAR(32) NOT NULL,
		sender_id VARCHAR(64) NOT NULL,
		message_type VARCHAR(32) NOT NULL DEFAULT 'text',
		is_internal BOOLEAN DEFAULT FALSE,
		payload JSONB NOT NULL,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS snippets (
		id VARCHAR(64) PRIMARY KEY,
		shortcut VARCHAR(64) UNIQUE NOT NULL,
		title VARCHAR(255) NOT NULL,
		content TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS audit_logs (
		id VARCHAR(64) PRIMARY KEY,
		action VARCHAR(64) NOT NULL,
		actor_name VARCHAR(255) DEFAULT '',
		role VARCHAR(32) DEFAULT '',
		details TEXT DEFAULT '',
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_messages_conv ON messages(conversation_id, created_at);
	CREATE INDEX IF NOT EXISTS idx_conversations_user ON conversations(user_id, updated_at);
	CREATE INDEX IF NOT EXISTS idx_conversations_status ON conversations(status);
	`

	_, err := p.db.Exec(ddl)
	return err
}

func (p *PostgresStore) seedDefaults() error {
	// Ensure default agent exists
	_, err := p.db.Exec("INSERT INTO agents (id, name, department, is_online) VALUES ($1, $2, $3, $4) ON CONFLICT (id) DO NOTHING",
		"agent-1", "CS Agent", "Customer Support", true)
	if err != nil {
		log.Printf("[POSTGRES SEED ERROR] Agent seed: %v", err)
	}

	// Ensure default customer user exists
	p.db.Exec("INSERT INTO users (id, name, email) VALUES ($1, $2, $3) ON CONFLICT (id) DO NOTHING",
		"cust-1", "Customer", "customer@dayantra.com")

	// Seed / update default auth accounts (admin/admin123, agent/agent123 and customer/customer123)
	adminPass := HashPassword("admin123")
	agentPass := HashPassword("agent123")
	custPass := HashPassword("customer123")

	_, err = p.db.Exec(`INSERT INTO auth_accounts (id, user_id, username, password_hash, role, name)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (username) DO UPDATE SET password_hash = EXCLUDED.password_hash, role = EXCLUDED.role, name = EXCLUDED.name`,
		"acc-admin-1", "agent-1", "admin", adminPass, "admin", "Super Admin CS")
	if err != nil {
		log.Printf("[POSTGRES SEED ERROR] Auth account admin seed: %v", err)
	}

	_, err = p.db.Exec(`INSERT INTO auth_accounts (id, user_id, username, password_hash, role, name)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (username) DO UPDATE SET password_hash = EXCLUDED.password_hash, role = EXCLUDED.role, name = EXCLUDED.name`,
		"acc-agent-1", "agent-1", "agent", agentPass, "agent", "CS Agent")
	if err != nil {
		log.Printf("[POSTGRES SEED ERROR] Auth account agent seed: %v", err)
	}

	_, err = p.db.Exec(`INSERT INTO auth_accounts (id, user_id, username, password_hash, role, name)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (username) DO UPDATE SET password_hash = EXCLUDED.password_hash, role = EXCLUDED.role, name = EXCLUDED.name`,
		"acc-cust-1", "cust-1", "customer", custPass, "customer", "Customer")
	if err != nil {
		log.Printf("[POSTGRES SEED ERROR] Auth account customer seed: %v", err)
	}

	return nil
}

// User Methods
func (p *PostgresStore) CreateUser(name, email string) (models.User, error) {
	u := models.User{
		ID:        NewID(),
		Name:      name,
		Email:     email,
		CreatedAt: time.Now().UTC(),
	}
	_, err := p.db.Exec("INSERT INTO users (id, name, email, created_at) VALUES ($1, $2, $3, $4)",
		u.ID, u.Name, u.Email, u.CreatedAt)
	if err != nil {
		return models.User{}, err
	}
	return u, nil
}

// GetUser returns a user by ID from PostgreSQL.
func (p *PostgresStore) GetUser(id string) (models.User, error) {
	row := p.db.QueryRow("SELECT id, name, email, created_at FROM users WHERE id = $1", id)
	var u models.User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)
	if err == sql.ErrNoRows {
		return models.User{}, ErrNotFound
	}
	return u, err
}

// GetUserByEmail returns a user by email from PostgreSQL.
func (p *PostgresStore) GetUserByEmail(email string) (models.User, error) {
	row := p.db.QueryRow("SELECT id, name, email, created_at FROM users WHERE LOWER(email) = LOWER($1)", email)
	var u models.User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)
	if err == sql.ErrNoRows {
		return models.User{}, ErrNotFound
	}
	return u, err
}

// Auth Methods
func (p *PostgresStore) CreateAuthAccount(account models.AuthAccount) (models.AuthAccount, error) {
	if account.ID == "" {
		account.ID = NewID()
	}

	_, err := p.db.Exec(
		"INSERT INTO auth_accounts (id, user_id, username, password_hash, role, name) VALUES ($1, $2, $3, $4, $5, $6)",
		account.ID, account.EntityID, account.Username, account.PasswordHash, account.Role, account.Name,
	)
	if err != nil {
		if strings.Contains(err.Error(), "unique") || strings.Contains(err.Error(), "duplicate") {
			return models.AuthAccount{}, ErrDuplicateUsername
		}
		return models.AuthAccount{}, err
	}
	return account, nil
}

func (p *PostgresStore) GetAuthAccount(username string) (models.AuthAccount, error) {
	row := p.db.QueryRow("SELECT id, user_id, username, password_hash, role, name FROM auth_accounts WHERE LOWER(username) = LOWER($1)", username)
	var acc models.AuthAccount
	err := row.Scan(&acc.ID, &acc.EntityID, &acc.Username, &acc.PasswordHash, &acc.Role, &acc.Name)
	if err == sql.ErrNoRows {
		return models.AuthAccount{}, ErrNotFound
	}
	return acc, err
}

// Conversation Methods
func (p *PostgresStore) CreateConversation(userID string) (models.Conversation, error) {
	now := time.Now().UTC()
	conv := models.Conversation{
		ID:        NewID(),
		UserID:    userID,
		Status:    models.StatusBotActive,
		Sentiment: "neutral",
		Category:  "Umum",
		Priority:  "medium",
		Subject:   "",
		CreatedAt: now,
		UpdatedAt: now,
	}

	_, err := p.db.Exec(
		"INSERT INTO conversations (id, user_id, agent_id, status, sentiment, category, priority, subject, rating, feedback, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)",
		conv.ID, conv.UserID, conv.AgentID, conv.Status, conv.Sentiment, conv.Category, conv.Priority, conv.Subject, conv.Rating, conv.Feedback, conv.CreatedAt, conv.UpdatedAt,
	)
	return conv, err
}

func (p *PostgresStore) GetConversation(id string) (models.Conversation, error) {
	row := p.db.QueryRow(`SELECT id, user_id, COALESCE(agent_id, ''), status, COALESCE(sentiment, 'neutral'), 
		COALESCE(category, 'Umum'), COALESCE(priority, 'medium'), COALESCE(subject, ''),
		COALESCE(rating, 0), COALESCE(feedback, ''), rated_at, created_at, updated_at FROM conversations WHERE id = $1`, id)

	var c models.Conversation
	var ratedAt sql.NullTime
	err := row.Scan(&c.ID, &c.UserID, &c.AgentID, &c.Status, &c.Sentiment, &c.Category, &c.Priority, &c.Subject, &c.Rating, &c.Feedback, &ratedAt, &c.CreatedAt, &c.UpdatedAt)
	if err == sql.ErrNoRows {
		return models.Conversation{}, ErrNotFound
	}
	if ratedAt.Valid {
		c.RatedAt = &ratedAt.Time
	}
	return c, err
}

func (p *PostgresStore) GetLatestConversationForUser(userID string) (models.Conversation, error) {
	row := p.db.QueryRow(`SELECT id, user_id, COALESCE(agent_id, ''), status, COALESCE(sentiment, 'neutral'), 
		COALESCE(category, 'Umum'), COALESCE(priority, 'medium'), COALESCE(subject, ''),
		COALESCE(rating, 0), COALESCE(feedback, ''), rated_at, created_at, updated_at 
		FROM conversations WHERE user_id = $1 ORDER BY updated_at DESC LIMIT 1`, userID)

	var c models.Conversation
	var ratedAt sql.NullTime
	err := row.Scan(&c.ID, &c.UserID, &c.AgentID, &c.Status, &c.Sentiment, &c.Category, &c.Priority, &c.Subject, &c.Rating, &c.Feedback, &ratedAt, &c.CreatedAt, &c.UpdatedAt)
	if err == sql.ErrNoRows {
		return models.Conversation{}, ErrNotFound
	}
	if ratedAt.Valid {
		c.RatedAt = &ratedAt.Time
	}
	return c, err
}

func (p *PostgresStore) ListConversations() ([]models.Conversation, error) {
	rows, err := p.db.Query(`SELECT id, user_id, COALESCE(agent_id, ''), status, COALESCE(sentiment, 'neutral'), 
		COALESCE(category, 'Umum'), COALESCE(priority, 'medium'), COALESCE(subject, ''),
		COALESCE(rating, 0), COALESCE(feedback, ''), rated_at, created_at, updated_at FROM conversations ORDER BY updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.Conversation{}
	for rows.Next() {
		var c models.Conversation
		var ratedAt sql.NullTime
		if err := rows.Scan(&c.ID, &c.UserID, &c.AgentID, &c.Status, &c.Sentiment, &c.Category, &c.Priority, &c.Subject, &c.Rating, &c.Feedback, &ratedAt, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		if ratedAt.Valid {
			c.RatedAt = &ratedAt.Time
		}
		list = append(list, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return list, nil
}

func (p *PostgresStore) AssignAgent(convID, agentID string) (models.Conversation, error) {
	now := time.Now().UTC()
	_, err := p.db.Exec(`UPDATE conversations SET agent_id = $1, status = $2, updated_at = $3 WHERE id = $4`,
		agentID, models.StatusAgentActive, now, convID)
	if err != nil {
		return models.Conversation{}, err
	}
	return p.GetConversation(convID)
}

func (p *PostgresStore) UpdateStatus(convID, status string) (models.Conversation, error) {
	now := time.Now().UTC()
	_, err := p.db.Exec(`UPDATE conversations SET status = $1, updated_at = $2 WHERE id = $3`, status, now, convID)
	if err != nil {
		return models.Conversation{}, err
	}
	return p.GetConversation(convID)
}

func (p *PostgresStore) HandoffTicket(convID, category, priority, subject string) (models.Conversation, error) {
	now := time.Now().UTC()
	_, err := p.db.Exec(`UPDATE conversations SET status = $1, category = $2, priority = $3, subject = $4, updated_at = $5 WHERE id = $6`,
		models.StatusQueued, category, priority, subject, now, convID)
	if err != nil {
		return models.Conversation{}, err
	}
	return p.GetConversation(convID)
}

func (p *PostgresStore) DeleteConversation(convID string) error {
	// Messages are deleted automatically via ON DELETE CASCADE foreign key constraint,
	// but we execute explicit DELETE for safety.
	_, _ = p.db.Exec(`DELETE FROM messages WHERE conversation_id = $1`, convID)
	res, err := p.db.Exec(`DELETE FROM conversations WHERE id = $1`, convID)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err == nil && rows == 0 {
		return ErrNotFound
	}
	return nil
}

// Message Methods
func (p *PostgresStore) AddMessage(msg models.Message) (models.Message, error) {
	if msg.ID == "" {
		msg.ID = NewID()
	}
	if msg.CreatedAt.IsZero() {
		msg.CreatedAt = time.Now().UTC()
	}

	payloadBytes, err := json.Marshal(msg.Payload)
	if err != nil {
		return models.Message{}, fmt.Errorf("marshal payload error: %w", err)
	}

	// Calculate sentiment tagging
	sentiment := "neutral"
	if msg.SenderType == models.SenderUser {
		text, _ := msg.Payload["text"].(string)
		lower := strings.ToLower(text)
		if containsAny(lower, []string{"kecewa", "marah", "jelek", "buruk", "parah", "rugi", "bohong"}) {
			sentiment = "frustrated"
		} else if containsAny(lower, []string{"urgent", "batal", "rusak", "error", "gagal", "tolong", "darurat"}) {
			sentiment = "urgent"
		} else if containsAny(lower, []string{"terima kasih", "makasih", "bagus", "mantap", "keren", "suka", "love"}) {
			sentiment = "positive"
		}
	}

	_, err = p.db.Exec(
		"INSERT INTO messages (id, conversation_id, sender_type, sender_id, message_type, is_internal, payload, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)",
		msg.ID, msg.ConversationID, msg.SenderType, msg.SenderID, msg.MessageType, msg.IsInternal, payloadBytes, msg.CreatedAt,
	)
	if err != nil {
		return models.Message{}, err
	}

	// Update conversation updated_at and sentiment
	if sentiment != "neutral" {
		p.db.Exec("UPDATE conversations SET updated_at = $1, sentiment = $2 WHERE id = $3", msg.CreatedAt, sentiment, msg.ConversationID)
	} else {
		p.db.Exec("UPDATE conversations SET updated_at = $1 WHERE id = $2", msg.CreatedAt, msg.ConversationID)
	}

	return msg, nil
}

func (p *PostgresStore) GetMessages(convID string) ([]models.Message, error) {
	rows, err := p.db.Query(`SELECT id, conversation_id, sender_type, sender_id, message_type, is_internal, payload, created_at 
		FROM messages WHERE conversation_id = $1 ORDER BY created_at ASC`, convID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	msgs := []models.Message{}
	for rows.Next() {
		var m models.Message
		var payloadBytes []byte
		if err := rows.Scan(&m.ID, &m.ConversationID, &m.SenderType, &m.SenderID, &m.MessageType, &m.IsInternal, &payloadBytes, &m.CreatedAt); err != nil {
			return nil, err
		}
		if len(payloadBytes) > 0 {
			json.Unmarshal(payloadBytes, &m.Payload)
		}
		msgs = append(msgs, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return msgs, nil
}

// Agent Methods
func (p *PostgresStore) ListAgents() ([]models.Agent, error) {
	rows, err := p.db.Query("SELECT id, name, department, is_online FROM agents ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	agents := []models.Agent{}
	for rows.Next() {
		var a models.Agent
		if err := rows.Scan(&a.ID, &a.Name, &a.Department, &a.IsOnline); err != nil {
			return nil, err
		}
		agents = append(agents, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return agents, nil
}

func (p *PostgresStore) SetAgentOnline(agentID string, online bool) (models.Agent, error) {
	_, err := p.db.Exec("UPDATE agents SET is_online = $1 WHERE id = $2", online, agentID)
	if err != nil {
		return models.Agent{}, err
	}
	row := p.db.QueryRow("SELECT id, name, department, is_online FROM agents WHERE id = $1", agentID)
	var a models.Agent
	err = row.Scan(&a.ID, &a.Name, &a.Department, &a.IsOnline)
	return a, err
}

func (p *PostgresStore) CreateAgent(name, department, username, password string) (models.Agent, error) {
	agentID := NewID()
	_, err := p.db.Exec("INSERT INTO agents (id, name, department, is_online) VALUES ($1, $2, $3, $4)",
		agentID, name, department, true)
	if err != nil {
		return models.Agent{}, err
	}
	accID := NewID()
	passHash := HashPassword(password)
	_, _ = p.db.Exec("INSERT INTO auth_accounts (id, username, password_hash, role, entity_id, name) VALUES ($1, $2, $3, $4, $5, $6)",
		accID, username, passHash, "agent", agentID, name)

	return models.Agent{
		ID:         agentID,
		Name:       name,
		Department: department,
		IsOnline:   true,
	}, nil
}

func (p *PostgresStore) UpdateAgent(id, name, department string) (models.Agent, error) {
	_, err := p.db.Exec("UPDATE agents SET name = $1, department = $2 WHERE id = $3", name, department, id)
	if err != nil {
		return models.Agent{}, err
	}
	_, _ = p.db.Exec("UPDATE auth_accounts SET name = $1 WHERE entity_id = $2", name, id)
	return models.Agent{
		ID:         id,
		Name:       name,
		Department: department,
		IsOnline:   true,
	}, nil
}

func (p *PostgresStore) DeleteAgent(id string) error {
	_, err := p.db.Exec("DELETE FROM agents WHERE id = $1", id)
	_, _ = p.db.Exec("DELETE FROM auth_accounts WHERE entity_id = $1", id)
	return err
}

// CSAT & Analytics
func (p *PostgresStore) SubmitCSAT(convID string, rating int, feedback string) (models.Conversation, error) {
	now := time.Now().UTC()
	_, err := p.db.Exec("UPDATE conversations SET rating = $1, feedback = $2, rated_at = $3, updated_at = $4 WHERE id = $5",
		rating, feedback, now, now, convID)
	if err != nil {
		return models.Conversation{}, err
	}
	return p.GetConversation(convID)
}

func (p *PostgresStore) ListSnippets() ([]models.Snippet, error) {
	rows, err := p.db.Query("SELECT id, shortcut, title, content FROM snippets ORDER BY shortcut ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	snippets := []models.Snippet{}
	for rows.Next() {
		var s models.Snippet
		if err := rows.Scan(&s.ID, &s.Shortcut, &s.Title, &s.Content); err != nil {
			return nil, err
		}
		snippets = append(snippets, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return snippets, nil
}

func (p *PostgresStore) CreateSnippet(shortcut, title, content string) (models.Snippet, error) {
	id := NewID()
	if !strings.HasPrefix(shortcut, "/") {
		shortcut = "/" + shortcut
	}
	_, err := p.db.Exec("INSERT INTO snippets (id, shortcut, title, content) VALUES ($1, $2, $3, $4)",
		id, shortcut, title, content)
	if err != nil {
		return models.Snippet{}, err
	}
	return models.Snippet{ID: id, Shortcut: shortcut, Title: title, Content: content}, nil
}

func (p *PostgresStore) UpdateSnippet(id, shortcut, title, content string) (models.Snippet, error) {
	if !strings.HasPrefix(shortcut, "/") {
		shortcut = "/" + shortcut
	}
	_, err := p.db.Exec("UPDATE snippets SET shortcut = $1, title = $2, content = $3 WHERE id = $4",
		shortcut, title, content, id)
	if err != nil {
		return models.Snippet{}, err
	}
	return models.Snippet{ID: id, Shortcut: shortcut, Title: title, Content: content}, nil
}

func (p *PostgresStore) DeleteSnippet(id string) error {
	_, err := p.db.Exec("DELETE FROM snippets WHERE id = $1", id)
	return err
}

func (p *PostgresStore) GetAnalytics() (map[string]interface{}, error) {
	var totalConversations int
	p.db.QueryRow("SELECT COUNT(*) FROM conversations").Scan(&totalConversations)

	statusBreakdown := map[string]int{
		"bot_active":   0,
		"queued":       0,
		"agent_active": 0,
		"resolved":     0,
	}

	rows, err := p.db.Query("SELECT status, COUNT(*) FROM conversations GROUP BY status")
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var st string
			var cnt int
			if err := rows.Scan(&st, &cnt); err == nil {
				statusBreakdown[st] = cnt
			}
		}
		_ = rows.Err()
	}

	var sumRating, totalRatings int
	ratingBreakdown := map[int]int{1: 0, 2: 0, 3: 0, 4: 0, 5: 0}

	rRows, err := p.db.Query("SELECT rating, COUNT(*) FROM conversations WHERE rating > 0 GROUP BY rating")
	if err == nil {
		defer rRows.Close()
		for rRows.Next() {
			var r, cnt int
			if err := rRows.Scan(&r, &cnt); err == nil {
				ratingBreakdown[r] = cnt
				sumRating += (r * cnt)
				totalRatings += cnt
			}
		}
		_ = rRows.Err()
	}

	var avg float64 = 5.0
	if totalRatings > 0 {
		avg = float64(sumRating) / float64(totalRatings)
	}

	return map[string]interface{}{
		"totalConversations": totalConversations,
		"statusBreakdown":    statusBreakdown,
		"csat": map[string]interface{}{
			"averageRating":   avg,
			"totalRatings":    totalRatings,
			"ratingBreakdown": ratingBreakdown,
		},
	}, nil
}

func (p *PostgresStore) ListAuditLogs() ([]models.AuditLog, error) {
	rows, err := p.db.Query("SELECT id, action, actor_name, role, details, created_at FROM audit_logs ORDER BY created_at DESC LIMIT 100")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs := []models.AuditLog{}
	for rows.Next() {
		var l models.AuditLog
		if err := rows.Scan(&l.ID, &l.Action, &l.ActorName, &l.Role, &l.Details, &l.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return logs, nil
}

func (p *PostgresStore) RecordAuditLog(action, actorName, role, details string) error {
	id := NewID()
	now := time.Now().UTC()
	_, err := p.db.Exec("INSERT INTO audit_logs (id, action, actor_name, role, details, created_at) VALUES ($1, $2, $3, $4, $5, $6)",
		id, action, actorName, role, details, now)
	return err
}
