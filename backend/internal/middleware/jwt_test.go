package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestJWTMiddleware_GenerateAndValidateToken(t *testing.T) {
	config := &JWTConfig{
		Secret:          "test-secret-key",
		Issuer:          "test-issuer",
		Audience:        "test-audience",
		RefreshTokenTTL: 86400, // 24 hours
	}

	jwtMiddleware := NewJWTMiddleware(config)

	// Test token generation
	claims := &Claims{
		TenantID: "tenant-123",
		UserID:   "user-456",
		Email:    "test@example.com",
		Provider: "google",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    config.Issuer,
			Audience:  []string{config.Audience},
		},
	}

	token, err := jwtMiddleware.GenerateToken(claims)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	if token == "" {
		t.Fatal("Generated token is empty")
	}

	// Test token validation
	validClaims, err := jwtMiddleware.validateToken(token)
	if err != nil {
		t.Fatalf("Failed to validate token: %v", err)
	}

	if validClaims.TenantID != claims.TenantID {
		t.Errorf("Expected tenant_id %s, got %s", claims.TenantID, validClaims.TenantID)
	}

	if validClaims.UserID != claims.UserID {
		t.Errorf("Expected user_id %s, got %s", claims.UserID, validClaims.UserID)
	}

	if validClaims.Email != claims.Email {
		t.Errorf("Expected email %s, got %s", claims.Email, validClaims.Email)
	}
}

func TestJWTMiddleware_ExtractToken(t *testing.T) {
	config := &JWTConfig{
		Secret: "test-secret",
	}

	jwtMiddleware := NewJWTMiddleware(config)

	tests := []struct {
		name          string
		authHeader    string
		expectedToken string
		expectedError bool
	}{
		{
			name:          "Valid Bearer token",
			authHeader:    "Bearer valid-token-123",
			expectedToken: "valid-token-123",
			expectedError: false,
		},
		{
			name:          "Missing Authorization header",
			authHeader:    "",
			expectedToken: "",
			expectedError: true,
		},
		{
			name:          "Invalid format - no Bearer",
			authHeader:    "valid-token-123",
			expectedToken: "",
			expectedError: true,
		},
		{
			name:          "Invalid format - wrong prefix",
			authHeader:    "Basic valid-token-123",
			expectedToken: "",
			expectedError: true,
		},
		{
			name:          "Empty token",
			authHeader:    "Bearer ",
			expectedToken: "",
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}

			token, err := jwtMiddleware.extractToken(req)

			if tt.expectedError && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectedError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
			if !tt.expectedError && token != tt.expectedToken {
				t.Errorf("Expected token %s, got %s", tt.expectedToken, token)
			}
		})
	}
}

func TestJWTMiddleware_ShouldSkip(t *testing.T) {
	config := &JWTConfig{
		Secret:    "test-secret",
		SkipPaths: []string{"/health", "/api/auth/login"},
	}

	jwtMiddleware := NewJWTMiddleware(config)

	tests := []struct {
		name     string
		path     string
		expected bool
	}{
		{
			name:     "Health check path",
			path:     "/health",
			expected: true,
		},
		{
			name:     "Login path",
			path:     "/api/auth/login",
			expected: true,
		},
		{
			name:     "API path",
			path:     "/api/users",
			expected: false,
		},
		{
			name:     "Root path",
			path:     "/",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := jwtMiddleware.shouldSkip(tt.path)
			if result != tt.expected {
				t.Errorf("Expected shouldSkip(%s) = %v, got %v", tt.path, tt.expected, result)
			}
		})
	}
}

func TestJWTMiddleware_Middleware(t *testing.T) {
	config := &JWTConfig{
		Secret:    "test-secret-key",
		Issuer:    "test-issuer",
		Audience:  "test-audience",
		SkipPaths: []string{"/health"},
	}

	jwtMiddleware := NewJWTMiddleware(config)

	// Create a test handler
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tenantID, _ := GetTenantID(r.Context())
		userID, _ := GetUserID(r.Context())
		email, _ := GetEmail(r.Context())

		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"tenant_id":"` + tenantID + `","user_id":"` + userID + `","email":"` + email + `"}`))
	})

	// Wrap with middleware
	wrappedHandler := jwtMiddleware.Middleware(testHandler)

	t.Run("Request without token", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/test", nil)
		rr := httptest.NewRecorder()

		wrappedHandler.ServeHTTP(rr, req)

		if rr.Code != http.StatusUnauthorized {
			t.Errorf("Expected status %d, got %d", http.StatusUnauthorized, rr.Code)
		}
	})

	t.Run("Request with valid token", func(t *testing.T) {
		// Generate a valid token
		claims := &Claims{
			TenantID: "tenant-123",
			UserID:   "user-456",
			Email:    "test@example.com",
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
				Issuer:    config.Issuer,
			Audience:  []string{config.Audience},
			},
		}

		token, err := jwtMiddleware.GenerateToken(claims)
		if err != nil {
			t.Fatalf("Failed to generate token: %v", err)
		}

		req := httptest.NewRequest("GET", "/api/test", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rr := httptest.NewRecorder()

		wrappedHandler.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected status %d, got %d", http.StatusOK, rr.Code)
		}
	})

	t.Run("Request to skipped path", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/health", nil)
		rr := httptest.NewRecorder()

		wrappedHandler.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected status %d, got %d", http.StatusOK, rr.Code)
		}
	})

	t.Run("Request with invalid token", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/test", nil)
		req.Header.Set("Authorization", "Bearer invalid-token")
		rr := httptest.NewRecorder()

		wrappedHandler.ServeHTTP(rr, req)

		if rr.Code != http.StatusUnauthorized {
			t.Errorf("Expected status %d, got %d", http.StatusUnauthorized, rr.Code)
		}
	})
}

func TestJWTMiddleware_GenerateAccessToken(t *testing.T) {
	config := &JWTConfig{
		Secret:          "test-secret-key",
		Issuer:          "test-issuer",
		Audience:        "test-audience",
		RefreshTokenTTL: 86400,
	}

	jwtMiddleware := NewJWTMiddleware(config)

	token, err := jwtMiddleware.GenerateAccessToken("tenant-123", "user-456", "test@example.com")
	if err != nil {
		t.Fatalf("Failed to generate access token: %v", err)
	}

	if token == "" {
		t.Fatal("Generated access token is empty")
	}

	// Validate the token
	claims, err := jwtMiddleware.validateToken(token)
	if err != nil {
		t.Fatalf("Failed to validate access token: %v", err)
	}

	if claims.TenantID != "tenant-123" {
		t.Errorf("Expected tenant_id 'tenant-123', got '%s'", claims.TenantID)
	}

	if claims.UserID != "user-456" {
		t.Errorf("Expected user_id 'user-456', got '%s'", claims.UserID)
	}

	if claims.Email != "test@example.com" {
		t.Errorf("Expected email 'test@example.com', got '%s'", claims.Email)
	}
}

func TestJWTMiddleware_GenerateRefreshToken(t *testing.T) {
	config := &JWTConfig{
		Secret:          "test-secret-key",
		Issuer:          "test-issuer",
		Audience:        "test-audience",
		RefreshTokenTTL: 86400,
	}

	jwtMiddleware := NewJWTMiddleware(config)

	token, err := jwtMiddleware.GenerateRefreshToken("tenant-123", "user-456")
	if err != nil {
		t.Fatalf("Failed to generate refresh token: %v", err)
	}

	if token == "" {
		t.Fatal("Generated refresh token is empty")
	}

	// Validate the token
	claims, err := jwtMiddleware.validateToken(token)
	if err != nil {
		t.Fatalf("Failed to validate refresh token: %v", err)
	}

	if claims.TenantID != "tenant-123" {
		t.Errorf("Expected tenant_id 'tenant-123', got '%s'", claims.TenantID)
	}

	if claims.UserID != "user-456" {
		t.Errorf("Expected user_id 'user-456', got '%s'", claims.UserID)
	}
}

func TestGetContextValues(t *testing.T) {
	ctx := context.Background()

	// Test with empty context
	tenantID, ok := GetTenantID(ctx)
	if ok {
		t.Error("Expected false for empty context")
	}
	if tenantID != "" {
		t.Error("Expected empty tenantID for empty context")
	}

	userID, ok := GetUserID(ctx)
	if ok {
		t.Error("Expected false for empty context")
	}
	if userID != "" {
		t.Error("Expected empty userID for empty context")
	}

	email, ok := GetEmail(ctx)
	if ok {
		t.Error("Expected false for empty context")
	}
	if email != "" {
		t.Error("Expected empty email for empty context")
	}

	// Test with populated context
	ctx = context.WithValue(ctx, TenantIDKey, "tenant-123")
	ctx = context.WithValue(ctx, UserIDKey, "user-456")
	ctx = context.WithValue(ctx, EmailKey, "test@example.com")

	tenantID, ok = GetTenantID(ctx)
	if !ok {
		t.Error("Expected true for populated context")
	}
	if tenantID != "tenant-123" {
		t.Errorf("Expected tenant_id 'tenant-123', got '%s'", tenantID)
	}

	userID, ok = GetUserID(ctx)
	if !ok {
		t.Error("Expected true for populated context")
	}
	if userID != "user-456" {
		t.Errorf("Expected user_id 'user-456', got '%s'", userID)
	}

	email, ok = GetEmail(ctx)
	if !ok {
		t.Error("Expected true for populated context")
	}
	if email != "test@example.com" {
		t.Errorf("Expected email 'test@example.com', got '%s'", email)
	}
}

func TestJWTMiddleware_ValidateTokenWithWrongSecret(t *testing.T) {
	config := &JWTConfig{
		Secret: "test-secret-key",
	}

	jwtMiddleware := NewJWTMiddleware(config)

	// Generate token with a different secret
	otherConfig := &JWTConfig{
		Secret: "wrong-secret-key",
	}
	otherJWTMiddleware := NewJWTMiddleware(otherConfig)

	claims := &Claims{
		TenantID: "tenant-123",
		UserID:   "user-456",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
		},
	}

	token, err := otherJWTMiddleware.GenerateToken(claims)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	// Try to validate with the original middleware
	_, err = jwtMiddleware.validateToken(token)
	if err == nil {
		t.Error("Expected error when validating with wrong secret")
	}
}

func TestJWTMiddleware_ValidateExpiredToken(t *testing.T) {
	config := &JWTConfig{
		Secret: "test-secret-key",
		Issuer: "test-issuer",
	}

	jwtMiddleware := NewJWTMiddleware(config)

	// Generate an expired token
	claims := &Claims{
		TenantID: "tenant-123",
		UserID:   "user-456",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)), // Expired 1 hour ago
			Issuer:    config.Issuer,
		},
	}

	token, err := jwtMiddleware.GenerateToken(claims)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	// Try to validate
	_, err = jwtMiddleware.validateToken(token)
	if err == nil {
		t.Error("Expected error when validating expired token")
	}
}
