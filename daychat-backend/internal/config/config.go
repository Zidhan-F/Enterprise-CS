// Package config loads runtime configuration from environment variables with
// sensible development defaults.
package config

import (
	"crypto/rand"
	"encoding/hex"
	"os"
)

// Config holds the application's runtime settings.
type Config struct {
	// Port is the TCP port the HTTP server listens on.
	Port string
	// AllowedOrigin is the CORS origin permitted to call the API and the
	// websocket endpoint (the local frontend dev server by default).
	AllowedOrigin string
	// TokenSecret is the HMAC-SHA256 key used to sign auth tokens.
	TokenSecret string
	// DatabaseURL is the PostgreSQL connection string. If empty, MemoryStore is used.
	DatabaseURL string
	// WAGatewayURL is the HTTP URL of the local or SaaS WhatsApp Gateway service.
	WAGatewayURL string
	// WebhookSecret is the shared secret key for authenticating webhook requests.
	WebhookSecret string
	// GoogleClientSecret & GoogleClientID for OAuth verification
	GoogleClientSecret string
	GoogleClientID     string
}

// Load reads configuration from the environment, applying defaults where a
// variable is unset or empty.
func Load() Config {
	return Config{
		Port:               getEnv("PORT", "8080"),
		AllowedOrigin:      getEnv("ALLOWED_ORIGIN", "http://localhost:5173"),
		TokenSecret:        getEnv("TOKEN_SECRET", randomSecret()),
		DatabaseURL:        getEnv("DATABASE_URL", "postgres://postgres:zidhan24@localhost:5432/daychat_db?sslmode=disable"),
		WAGatewayURL:       getEnv("WA_GATEWAY_URL", "http://localhost:3000"),
		WebhookSecret:      getEnv("WEBHOOK_SECRET", "daychat-wa-secret-token-key"),
		GoogleClientSecret: getEnv("GOOGLE_CLIENT_SECRET", ""),
		GoogleClientID:     getEnv("GOOGLE_CLIENT_ID", ""),
	}
}

// getEnv returns the value of the environment variable named key, or def if it
// is unset or empty.
func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// randomSecret generates a random 32-byte hex string for development use.
func randomSecret() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "daychat-dev-secret-change-me"
	}
	return hex.EncodeToString(b)
}

