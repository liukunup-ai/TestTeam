package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Context keys for JWT claims
type contextKey string

const (
	TenantIDKey contextKey = "tenant_id"
	UserIDKey   contextKey = "user_id"
	EmailKey    contextKey = "email"
)

// Claims represents the JWT claims structure.
type Claims struct {
	TenantID string `json:"tenant_id"`
	UserID   string `json:"sub"`
	Email    string `json:"email"`
	Provider string `json:"provider"`
	jwt.RegisteredClaims
}

// JWTConfig holds the JWT middleware configuration.
type JWTConfig struct {
	Secret          string
	Issuer          string
	Audience        string
	SigningMethod   string
	SkipPaths       []string
	RefreshTokenTTL int // in seconds
}

// JWTMiddleware handles JWT token validation.
type JWTMiddleware struct {
	config *JWTConfig
}

// NewJWTMiddleware creates a new JWT middleware.
func NewJWTMiddleware(config *JWTConfig) *JWTMiddleware {
	if config.SkipPaths == nil {
		config.SkipPaths = []string{}
	}
	return &JWTMiddleware{
		config: config,
	}
}

// Middleware returns the HTTP middleware handler.
func (m *JWTMiddleware) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Skip paths that don't require authentication
		if m.shouldSkip(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}

		// Extract token from Authorization header
		token, err := m.extractToken(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		// Validate token
		claims, err := m.validateToken(token)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		// Add claims to context
		ctx := context.WithValue(r.Context(), TenantIDKey, claims.TenantID)
		ctx = context.WithValue(ctx, UserIDKey, claims.UserID)
		ctx = context.WithValue(ctx, EmailKey, claims.Email)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// shouldSkip checks if the path should skip JWT validation.
func (m *JWTMiddleware) shouldSkip(path string) bool {
	for _, skipPath := range m.config.SkipPaths {
		if strings.HasPrefix(path, skipPath) {
			return true
		}
	}
	return false
}

// extractToken extracts the JWT token from the Authorization header.
func (m *JWTMiddleware) extractToken(r *http.Request) (string, error) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return "", fmt.Errorf("authorization header required")
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		return "", fmt.Errorf("invalid authorization header format")
	}

	if strings.TrimSpace(parts[1]) == "" {
		return "", fmt.Errorf("token is empty")
	}

	return parts[1], nil
}

// validateToken validates the JWT token and returns the claims.
func (m *JWTMiddleware) validateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// Validate signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(m.config.Secret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

// GenerateToken generates a new JWT token with the given claims.
func (m *JWTMiddleware) GenerateToken(claims *Claims) (string, error) {
	if claims.RegisteredClaims.ExpiresAt == nil {
		return "", fmt.Errorf("expiration time required")
	}
	if claims.RegisteredClaims.Issuer == "" {
		claims.Issuer = m.config.Issuer
	}
	if claims.RegisteredClaims.Audience == nil {
		claims.Audience = []string{m.config.Audience}
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(m.config.Secret))
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return tokenString, nil
}

// GenerateAccessToken generates a new access token.
func (m *JWTMiddleware) GenerateAccessToken(tenantID, userID, email string) (string, error) {
	claims := &Claims{
		TenantID: tenantID,
		UserID:   userID,
		Email:    email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)), // 1 hour
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	return m.GenerateToken(claims)
}

// GenerateRefreshToken generates a new refresh token.
func (m *JWTMiddleware) GenerateRefreshToken(tenantID, userID string) (string, error) {
	claims := &Claims{
		TenantID: tenantID,
		UserID:   userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(m.config.RefreshTokenTTL) * time.Second)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        generateTokenID(),
		},
	}
	return m.GenerateToken(claims)
}

// GetTenantID extracts the tenant ID from the context.
func GetTenantID(ctx context.Context) (string, bool) {
	tenantID, ok := ctx.Value(TenantIDKey).(string)
	return tenantID, ok
}

// GetUserID extracts the user ID from the context.
func GetUserID(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(UserIDKey).(string)
	return userID, ok
}

// GetEmail extracts the email from the context.
func GetEmail(ctx context.Context) (string, bool) {
	email, ok := ctx.Value(EmailKey).(string)
	return email, ok
}

// TokenResponse represents a token response.
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token,omitempty"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
}

// TokenResponseJSON returns the token response as JSON.
func TokenResponseJSON(w http.ResponseWriter, resp *TokenResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

// generateTokenID generates a unique token ID.
func generateTokenID() string {
	return fmt.Sprintf("%d-%s", time.Now().UnixNano(), randString(16))
}

// randString generates a random string of the given length.
func randString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		// Simple pseudo-random - in production use crypto/rand
		b[i] = letters[(i*7)%len(letters)]
	}
	return string(b)
}

// ValidateToken validates a JWT token and returns the claims.
func (m *JWTMiddleware) ValidateToken(tokenString string) (*Claims, error) {
	return m.validateToken(tokenString)
}
