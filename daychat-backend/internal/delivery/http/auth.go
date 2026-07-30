// Package http — auth.go provides login, token validation, and middleware.
package http

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"daychat-cs/internal/models"
	"daychat-cs/internal/store"
)

// tokenTTL is how long a token is valid.
const tokenTTL = 24 * time.Hour

// contextKey is used to store auth claims in the request context.
type contextKey string

const claimsKey contextKey = "auth_claims"

// AuthClaims are the values encoded in every signed token.
type AuthClaims struct {
	AccountID string `json:"accountId"`
	Username  string `json:"username"`
	Role      string `json:"role"`
	EntityID  string `json:"entityId"`
	Name      string `json:"name"`
	ExpiresAt int64  `json:"exp"`
}

// AuthHandler bundles auth-specific dependencies.
type AuthHandler struct {
	store  store.Store
	secret string
}

// NewAuthHandler constructs an AuthHandler.
func NewAuthHandler(st store.Store, secret string) *AuthHandler {
	return &AuthHandler{store: st, secret: secret}
}

// Register wires the auth routes.
func (a *AuthHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/auth/login", a.handleLogin)
	mux.HandleFunc("POST /api/auth/signup", a.handleSignup)
	mux.HandleFunc("POST /api/auth/google", a.handleGoogleAuth)
	mux.HandleFunc("GET /api/auth/me", a.handleMe)
}

// loginRequest is the expected JSON body for POST /api/auth/login.
type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// handleLogin validates credentials and returns a signed token.
func (a *AuthHandler) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if strings.TrimSpace(req.Username) == "" || strings.TrimSpace(req.Password) == "" {
		writeError(w, http.StatusBadRequest, "username and password are required")
		return
	}

	acct, err := a.store.GetAuthAccount(req.Username)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}
	if !store.CheckPassword(req.Password, acct.PasswordHash) {
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}

	claims := AuthClaims{
		AccountID: acct.ID,
		Username:  acct.Username,
		Role:      acct.Role,
		EntityID:  acct.EntityID,
		Name:      acct.Name,
		ExpiresAt: time.Now().Add(tokenTTL).Unix(),
	}

	token, err := a.signToken(claims)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create token")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"token": token,
		"user":  claims,
	})
}

// signupRequest is the expected JSON body for POST /api/auth/signup.
type signupRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Name     string `json:"name"`
	Email    string `json:"email"`
}

// handleSignup registers a new customer account and returns a signed token so
// the client is logged in immediately after signing up. Only customer accounts
// can be created through public signup; agent accounts are provisioned
// separately.
func (a *AuthHandler) handleSignup(w http.ResponseWriter, r *http.Request) {
	var req signupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	req.Username = strings.TrimSpace(req.Username)
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(req.Email)

	if req.Username == "" || strings.TrimSpace(req.Password) == "" {
		writeError(w, http.StatusBadRequest, "username and password are required")
		return
	}
	if len(req.Password) < 6 {
		writeError(w, http.StatusBadRequest, "password must be at least 6 characters")
		return
	}
	if req.Name == "" {
		req.Name = req.Username
	}

	// Create the underlying customer user record first.
	user, err := a.store.CreateUser(req.Name, req.Email)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create user")
		return
	}

	// Create the auth account (role customer) linked to the user.
	account, err := a.store.CreateAuthAccount(models.AuthAccount{
		Username:     req.Username,
		PasswordHash: store.HashPassword(req.Password),
		Role:         "customer",
		EntityID:     user.ID,
		Name:         req.Name,
	})
	if err != nil {
		if errors.Is(err, store.ErrDuplicateUsername) {
			writeError(w, http.StatusConflict, "username already taken")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to create account")
		return
	}

	claims := AuthClaims{
		AccountID: account.ID,
		Username:  account.Username,
		Role:      account.Role,
		EntityID:  account.EntityID,
		Name:      account.Name,
		ExpiresAt: time.Now().Add(tokenTTL).Unix(),
	}

	token, err := a.signToken(claims)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create token")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"token": token,
		"user":  claims,
	})
}

// googleAuthRequest is the JSON body for POST /api/auth/google.
type googleAuthRequest struct {
	Credential string `json:"credential"`
	Email      string `json:"email,omitempty"`
	Name       string `json:"name,omitempty"`
	GoogleID   string `json:"googleId,omitempty"`
}

// handleGoogleAuth authenticates or registers a customer via Google OAuth.
func (a *AuthHandler) handleGoogleAuth(w http.ResponseWriter, r *http.Request) {
	var req googleAuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	email := strings.TrimSpace(req.Email)
	name := strings.TrimSpace(req.Name)

	if email == "" && req.Credential != "" {
		parts := strings.Split(req.Credential, ".")
		if len(parts) >= 2 {
			// Pad base64 string if needed
			seg := parts[1]
			if l := len(seg) % 4; l > 0 {
				seg += strings.Repeat("=", 4-l)
			}
			payloadBytes, err := base64.URLEncoding.DecodeString(seg)
			if err == nil {
				var googleClaims struct {
					Email string `json:"email"`
					Name  string `json:"name"`
				}
				if json.Unmarshal(payloadBytes, &googleClaims) == nil {
					if googleClaims.Email != "" {
						email = googleClaims.Email
					}
					if googleClaims.Name != "" {
						name = googleClaims.Name
					}
				}
			}
		}
	}

	if email == "" {
		writeError(w, http.StatusBadRequest, "google email is required")
		return
	}
	if name == "" {
		name = strings.Split(email, "@")[0]
	}

	acct, err := a.store.GetAuthAccount(email)
	if err != nil {
		user, err := a.store.CreateUser(name, email)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to create user")
			return
		}
		newAcct, err := a.store.CreateAuthAccount(models.AuthAccount{
			Username:     email,
			PasswordHash: store.HashPassword(store.NewID()),
			Role:         "customer",
			EntityID:     user.ID,
			Name:         name,
		})
		if err != nil && !errors.Is(err, store.ErrDuplicateUsername) {
			writeError(w, http.StatusInternalServerError, "failed to create auth account")
			return
		}
		if err == nil {
			acct = newAcct
		} else {
			acct, _ = a.store.GetAuthAccount(email)
		}
	}

	claims := AuthClaims{
		AccountID: acct.ID,
		Username:  acct.Username,
		Role:      acct.Role,
		EntityID:  acct.EntityID,
		Name:      acct.Name,
		ExpiresAt: time.Now().Add(tokenTTL).Unix(),
	}

	token, err := a.signToken(claims)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create token")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"token": token,
		"user":  claims,
	})
}

// handleMe returns the authenticated user's claims.
func (a *AuthHandler) handleMe(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r)
	if claims == nil {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	writeJSON(w, http.StatusOK, claims)
}

// AuthMiddleware validates the Authorization header and injects claims into the
// request context. Unauthenticated requests receive a 401 response.
func (a *AuthHandler) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := extractBearerToken(r)
		if token == "" {
			writeError(w, http.StatusUnauthorized, "missing authorization token")
			return
		}

		claims, err := a.validateToken(token)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}

		ctx := context.WithValue(r.Context(), claimsKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RoleMiddleware ensures the authenticated user has the required role.
func RoleMiddleware(role string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims := GetClaims(r)
		if claims == nil {
			writeError(w, http.StatusUnauthorized, "not authenticated")
			return
		}
		if claims.Role != role {
			writeError(w, http.StatusForbidden, "insufficient permissions")
			return
		}
		next(w, r)
	}
}

// GetClaims extracts AuthClaims from the request context.
func GetClaims(r *http.Request) *AuthClaims {
	if v, ok := r.Context().Value(claimsKey).(*AuthClaims); ok {
		return v
	}
	return nil
}

// ValidateTokenString is exported for use by the WebSocket upgrade handler.
func (a *AuthHandler) ValidateTokenString(token string) (*AuthClaims, error) {
	return a.validateToken(token)
}

// --- token signing / validation ---

// signToken creates an HMAC-SHA256 signed token string.
// Format: base64(json_claims).signature
func (a *AuthHandler) signToken(claims AuthClaims) (string, error) {
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	payloadHex := hex.EncodeToString(payload)
	sig := a.hmacSign(payloadHex)
	return payloadHex + "." + sig, nil
}

// validateToken parses and validates a signed token string.
func (a *AuthHandler) validateToken(token string) (*AuthClaims, error) {
	parts := strings.SplitN(token, ".", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("malformed token")
	}
	payloadHex, sig := parts[0], parts[1]

	// Verify signature.
	expectedSig := a.hmacSign(payloadHex)
	if !hmac.Equal([]byte(sig), []byte(expectedSig)) {
		return nil, fmt.Errorf("invalid signature")
	}

	// Decode payload.
	payloadBytes, err := hex.DecodeString(payloadHex)
	if err != nil {
		return nil, fmt.Errorf("invalid payload encoding")
	}

	var claims AuthClaims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, fmt.Errorf("invalid payload")
	}

	// Check expiry.
	if time.Now().Unix() > claims.ExpiresAt {
		return nil, fmt.Errorf("token expired")
	}

	return &claims, nil
}

// hmacSign creates an HMAC-SHA256 signature of the data.
func (a *AuthHandler) hmacSign(data string) string {
	mac := hmac.New(sha256.New, []byte(a.secret))
	mac.Write([]byte(data))
	return hex.EncodeToString(mac.Sum(nil))
}

// extractBearerToken extracts a bearer token from the Authorization header.
func extractBearerToken(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimPrefix(auth, "Bearer ")
	}
	return ""
}
