-- Tabel Pengguna (Customer)
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) UNIQUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Tabel Agen (CS)
CREATE TABLE agents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    department VARCHAR(50),
    is_online BOOLEAN DEFAULT false
);

-- Tabel Percakapan (Sesi)
CREATE TABLE conversations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id),
    agent_id UUID REFERENCES agents(id) NULL, -- Null jika masih ditangani bot
    status VARCHAR(20) DEFAULT 'bot_active', -- bot_active, queued, agent_active, resolved
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Tabel Pesan
CREATE TABLE messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id UUID REFERENCES conversations(id),
    sender_type VARCHAR(10) NOT NULL, -- 'user', 'agent', 'bot'
    sender_id UUID, -- Referensi ke users(id) atau agents(id)
    message_type VARCHAR(10) DEFAULT 'text', -- 'text', 'image'
    payload JSONB NOT NULL, -- Cth: {"text": "Halo!"} atau {"url": "s3://..."}
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Indeks untuk mempercepat query riwayat chat
CREATE INDEX idx_messages_conversation_id ON messages(conversation_id);