package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/test-agent/backend/internal/middleware"
)

// OAuthProvider represents an OAuth provider type.
type OAuthProvider string

const (
	ProviderGoogle OAuthProvider = "google"
	ProviderGitHub OAuthProvider = "github"
)

// UserStore defines the interface for user storage.
type UserStore interface {
	Create(user *User) error
	Get(id string) (*User, error)
	GetByEmail(email string) (*User, error)
	Update(user *User) error
	Delete(id string) error
	List() ([]*User, error)
}

// User represents a user in the system.
type User struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	Email      string    `json:"email"`
	Name       string    `json:"name"`
	Provider   string    `json:"provider"`
	ProviderID string    `json:"provider_id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// OAuthConfig holds OAuth configuration.
type OAuthConfig struct {
	// Common
	ClientID     string
	ClientSecret string
	RedirectURL  string

	// Keycloak
	KeycloakURL   string
	KeycloakRealm string

	// JWT
	JWTSecret        string
	JWTIssuer        string
	JWTAudience      string
	JWTExpirySeconds int
	JWTRefreshTTL    int
}

// OAuthHandler handles OAuth authentication requests.
type OAuthHandler struct {
	userStore UserStore
	config    *OAuthConfig
	jwt       *middleware.JWTMiddleware
}

// NewOAuthHandler creates a new OAuth handler.
func NewOAuthHandler(userStore UserStore, config *OAuthConfig) *OAuthHandler {
	jwtConfig := &middleware.JWTConfig{
		Secret:          config.JWTSecret,
		Issuer:          config.JWTIssuer,
		Audience:        config.JWTAudience,
		RefreshTokenTTL: config.JWTRefreshTTL,
	}

	return &OAuthHandler{
		userStore: userStore,
		config:    config,
		jwt:       middleware.NewJWTMiddleware(jwtConfig),
	}
}

// OAuthStartRequest represents an OAuth start request.
type OAuthStartRequest struct {
	Provider    string `json:"provider"`
	TenantID    string `json:"tenant_id"`
	CallbackURL string `json:"callback_url,omitempty"`
}

// OAuthStartResponse represents an OAuth start response.
type OAuthStartResponse struct {
	AuthURL string `json:"auth_url"`
}

// HandleOAuthStart handles GET /api/auth/oauth/start.
func (h *OAuthHandler) HandleOAuthStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	provider := r.URL.Query().Get("provider")
	tenantID := r.URL.Query().Get("tenant_id")
	callbackURL := r.URL.Query().Get("callback_url")

	if provider == "" {
		http.Error(w, "provider is required", http.StatusBadRequest)
		return
	}

	if tenantID == "" {
		http.Error(w, "tenant_id is required", http.StatusBadRequest)
		return
	}

	authURL, err := h.buildAuthURL(provider, tenantID, callbackURL)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(OAuthStartResponse{AuthURL: authURL})
}

// buildAuthURL builds the OAuth authorization URL.
func (h *OAuthHandler) buildAuthURL(provider, tenantID, callbackURL string) (string, error) {
	var authURL string

	switch OAuthProvider(provider) {
	case ProviderGoogle:
		authURL = h.buildGoogleAuthURL(tenantID, callbackURL)
	case ProviderGitHub:
		authURL = h.buildGitHubAuthURL(tenantID, callbackURL)
	default:
		return "", fmt.Errorf("unsupported provider: %s", provider)
	}

	return authURL, nil
}

// buildGoogleAuthURL builds the Google OAuth authorization URL.
func (h *OAuthHandler) buildGoogleAuthURL(tenantID, callbackURL string) string {
	callback := h.config.RedirectURL
	if callbackURL != "" {
		callback = callbackURL
	}

	params := url.Values{}
	params.Set("client_id", h.config.ClientID)
	params.Set("redirect_uri", callback+"/google/callback")
	params.Set("response_type", "code")
	params.Set("scope", "openid email profile")
	params.Set("state", tenantID)
	params.Set("access_type", "offline")
	params.Set("prompt", "consent")

	return "https://accounts.google.com/o/oauth2/v2/auth?" + params.Encode()
}

// buildGitHubAuthURL builds the GitHub OAuth authorization URL.
func (h *OAuthHandler) buildGitHubAuthURL(tenantID, callbackURL string) string {
	callback := h.config.RedirectURL
	if callbackURL != "" {
		callback = callbackURL
	}

	params := url.Values{}
	params.Set("client_id", h.config.ClientID)
	params.Set("redirect_uri", callback+"/github/callback")
	params.Set("scope", "read:user user:email")
	params.Set("state", tenantID)

	return "https://github.com/login/oauth/authorize?" + params.Encode()
}

// OAuthCallbackRequest represents an OAuth callback request.
type OAuthCallbackRequest struct {
	Code  string `json:"code"`
	State string `json:"state"`
}

// HandleGoogleCallback handles GET /api/auth/oauth/google/callback.
func (h *OAuthHandler) HandleGoogleCallback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")

	if code == "" || state == "" {
		http.Error(w, "code and state are required", http.StatusBadRequest)
		return
	}

	tenantID := state

	// Exchange code for token
	tokenResp, err := h.exchangeGoogleCode(code)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to exchange code: %v", err), http.StatusInternalServerError)
		return
	}

	// Get user info from Google
	userInfo, err := h.getGoogleUserInfo(tokenResp.AccessToken)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to get user info: %v", err), http.StatusInternalServerError)
		return
	}

	// Create or update user
	user, err := h.findOrCreateUser(tenantID, userInfo.Email, userInfo.Name, string(ProviderGoogle), userInfo.ID)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to create user: %v", err), http.StatusInternalServerError)
		return
	}

	// Generate tokens
	accessToken, err := h.jwt.GenerateAccessToken(tenantID, user.ID, user.Email)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to generate access token: %v", err), http.StatusInternalServerError)
		return
	}

	refreshToken, err := h.jwt.GenerateRefreshToken(tenantID, user.ID)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to generate refresh token: %v", err), http.StatusInternalServerError)
		return
	}

	// Redirect to frontend with tokens
	frontendURL := fmt.Sprintf("/auth/callback?access_token=%s&refresh_token=%s&tenant_id=%s",
		accessToken, refreshToken, tenantID)
	http.Redirect(w, r, frontendURL, http.StatusTemporaryRedirect)
}

// HandleGitHubCallback handles GET /api/auth/oauth/github/callback.
func (h *OAuthHandler) HandleGitHubCallback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")

	if code == "" || state == "" {
		http.Error(w, "code and state are required", http.StatusBadRequest)
		return
	}

	tenantID := state

	// Exchange code for token
	tokenResp, err := h.exchangeGitHubCode(code)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to exchange code: %v", err), http.StatusInternalServerError)
		return
	}

	// Get user info from GitHub
	userInfo, err := h.getGitHubUserInfo(tokenResp.AccessToken)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to get user info: %v", err), http.StatusInternalServerError)
		return
	}

	// Create or update user
	user, err := h.findOrCreateUser(tenantID, userInfo.Email, userInfo.Name, string(ProviderGitHub), userInfo.ID)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to create user: %v", err), http.StatusInternalServerError)
		return
	}

	// Generate tokens
	accessToken, err := h.jwt.GenerateAccessToken(tenantID, user.ID, user.Email)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to generate access token: %v", err), http.StatusInternalServerError)
		return
	}

	refreshToken, err := h.jwt.GenerateRefreshToken(tenantID, user.ID)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to generate refresh token: %v", err), http.StatusInternalServerError)
		return
	}

	// Redirect to frontend with tokens
	frontendURL := fmt.Sprintf("/auth/callback?access_token=%s&refresh_token=%s&tenant_id=%s",
		accessToken, refreshToken, tenantID)
	http.Redirect(w, r, frontendURL, http.StatusTemporaryRedirect)
}

// GoogleTokenResponse represents Google's token response.
type GoogleTokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
	IDToken      string `json:"id_token"`
}

// exchangeGoogleCode exchanges the authorization code for tokens.
func (h *OAuthHandler) exchangeGoogleCode(code string) (*GoogleTokenResponse, error) {
	data := url.Values{}
	data.Set("code", code)
	data.Set("client_id", h.config.ClientID)
	data.Set("client_secret", h.config.ClientSecret)
	data.Set("redirect_uri", h.config.RedirectURL+"/google/callback")
	data.Set("grant_type", "authorization_code")

	req, err := http.NewRequest("POST", "https://oauth2.googleapis.com/token", strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to exchange code: %s", string(body))
	}

	var tokenResp GoogleTokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, err
	}

	return &tokenResp, nil
}

// GoogleUserInfo represents Google's user info response.
type GoogleUserInfo struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	Name          string `json:"name"`
	VerifiedEmail bool   `json:"verified_email"`
	Picture       string `json:"picture"`
}

// getGoogleUserInfo retrieves user info from Google.
func (h *OAuthHandler) getGoogleUserInfo(accessToken string) (*GoogleUserInfo, error) {
	req, err := http.NewRequest("GET", "https://www.googleapis.com/oauth2/v2/userinfo", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get user info: %s", string(body))
	}

	var userInfo GoogleUserInfo
	if err := json.Unmarshal(body, &userInfo); err != nil {
		return nil, err
	}

	return &userInfo, nil
}

// GitHubTokenResponse represents GitHub's token response.
type GitHubTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	Scope       string `json:"scope"`
}

// exchangeGitHubCode exchanges the authorization code for tokens.
func (h *OAuthHandler) exchangeGitHubCode(code string) (*GitHubTokenResponse, error) {
	data := url.Values{}
	data.Set("code", code)
	data.Set("client_id", h.config.ClientID)
	data.Set("client_secret", h.config.ClientSecret)
	data.Set("redirect_uri", h.config.RedirectURL+"/github/callback")

	req, err := http.NewRequest("POST", "https://github.com/login/oauth/access_token", strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to exchange code: %s", string(body))
	}

	var tokenResp GitHubTokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, err
	}

	return &tokenResp, nil
}

// GitHubUserInfo represents GitHub's user info response.
type GitHubUserInfo struct {
	ID    string `json:"id"`
	Login string `json:"login"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// GitHubEmail represents GitHub email response.
type GitHubEmail struct {
	Email    string `json:"email"`
	Primary  bool   `json:"primary"`
	Verified bool   `json:"verified"`
}

// getGitHubUserInfo retrieves user info from GitHub.
func (h *OAuthHandler) getGitHubUserInfo(accessToken string) (*GitHubUserInfo, error) {
	req, err := http.NewRequest("GET", "https://api.github.com/user", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get user info: %s", string(body))
	}

	var userInfo GitHubUserInfo
	if err := json.Unmarshal(body, &userInfo); err != nil {
		return nil, err
	}

	// Get email if not public
	if userInfo.Email == "" {
		email, err := h.getGitHubPrimaryEmail(accessToken)
		if err != nil {
			return nil, err
		}
		userInfo.Email = email
	}

	return &userInfo, nil
}

// getGitHubPrimaryEmail retrieves the primary email from GitHub.
func (h *OAuthHandler) getGitHubPrimaryEmail(accessToken string) (string, error) {
	req, err := http.NewRequest("GET", "https://api.github.com/user/emails", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to get emails: %s", string(body))
	}

	var emails []GitHubEmail
	if err := json.Unmarshal(body, &emails); err != nil {
		return "", err
	}

	for _, email := range emails {
		if email.Primary && email.Verified {
			return email.Email, nil
		}
	}

	return "", fmt.Errorf("no primary verified email found")
}

// findOrCreateUser finds or creates a user based on the OAuth provider.
func (h *OAuthHandler) findOrCreateUser(tenantID, email, name, provider, providerID string) (*User, error) {
	// Try to find existing user by email
	user, err := h.userStore.GetByEmail(email)
	if err == nil && user != nil {
		// Update provider info if different
		if user.Provider != provider {
			user.Provider = provider
			user.ProviderID = providerID
			user.UpdatedAt = time.Now()
			if err := h.userStore.Update(user); err != nil {
				return nil, err
			}
		}
		return user, nil
	}

	// Create new user
	newUser := &User{
		ID:         uuid.New().String(),
		TenantID:   tenantID,
		Email:      email,
		Name:       name,
		Provider:   provider,
		ProviderID: providerID,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := h.userStore.Create(newUser); err != nil {
		return nil, err
	}

	return newUser, nil
}

// HandleRefreshToken handles POST /api/auth/oauth/refresh.
func (h *OAuthHandler) HandleRefreshToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		RefreshToken string `json:"refresh_token"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.RefreshToken == "" {
		http.Error(w, "refresh_token is required", http.StatusBadRequest)
		return
	}

	// Validate refresh token
	claims, err := h.jwt.ValidateToken(req.RefreshToken)
	if err != nil {
		http.Error(w, "Invalid refresh token", http.StatusUnauthorized)
		return
	}

	// Generate new access token
	accessToken, err := h.jwt.GenerateAccessToken(claims.TenantID, claims.UserID, claims.Email)
	if err != nil {
		http.Error(w, "Failed to generate access token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"access_token": accessToken,
		"token_type":   "Bearer",
	})
}

// RegisterRoutes registers OAuth routes.
func (h *OAuthHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/auth/oauth/start", h.HandleOAuthStart)
	mux.HandleFunc("/api/auth/oauth/google/callback", h.HandleGoogleCallback)
	mux.HandleFunc("/api/auth/oauth/github/callback", h.HandleGitHubCallback)
	mux.HandleFunc("/api/auth/oauth/refresh", h.HandleRefreshToken)
}

// ValidateToken validates a JWT token and returns the claims.
func (h *OAuthHandler) ValidateToken(token string) (*middleware.Claims, error) {
	return h.jwt.ValidateToken(token)
}

// InMemoryUserStore is an in-memory implementation of UserStore.
type InMemoryUserStore struct {
	users   map[string]*User
	byEmail map[string]*User
}

// NewInMemoryUserStore creates a new in-memory user store.
func NewInMemoryUserStore() *InMemoryUserStore {
	return &InMemoryUserStore{
		users:   make(map[string]*User),
		byEmail: make(map[string]*User),
	}
}

// Create creates a new user.
func (s *InMemoryUserStore) Create(user *User) error {
	if user.ID == "" {
		user.ID = uuid.New().String()
	}
	s.users[user.ID] = user
	s.byEmail[user.Email] = user
	return nil
}

// Get retrieves a user by ID.
func (s *InMemoryUserStore) Get(id string) (*User, error) {
	user, ok := s.users[id]
	if !ok {
		return nil, fmt.Errorf("user not found")
	}
	return user, nil
}

// GetByEmail retrieves a user by email.
func (s *InMemoryUserStore) GetByEmail(email string) (*User, error) {
	user, ok := s.byEmail[email]
	if !ok {
		return nil, fmt.Errorf("user not found")
	}
	return user, nil
}

// Update updates an existing user.
func (s *InMemoryUserStore) Update(user *User) error {
	if _, ok := s.users[user.ID]; !ok {
		return fmt.Errorf("user not found")
	}
	s.users[user.ID] = user
	s.byEmail[user.Email] = user
	return nil
}

// Delete deletes a user.
func (s *InMemoryUserStore) Delete(id string) error {
	user, ok := s.users[id]
	if !ok {
		return fmt.Errorf("user not found")
	}
	delete(s.users, id)
	delete(s.byEmail, user.Email)
	return nil
}

// List lists all users.
func (s *InMemoryUserStore) List() []*User {
	users := make([]*User, 0, len(s.users))
	for _, user := range s.users {
		users = append(users, user)
	}
	return users
}

// ValidateToken is a standalone function for JWT validation.
func ValidateToken(ctx context.Context, tokenString string) (*middleware.Claims, error) {
	// This is a helper function that can be used by other handlers
	// It requires the JWT middleware to be configured
	// In production, this should be injected via a singleton or context
	return nil, fmt.Errorf("JWT middleware not configured")
}
