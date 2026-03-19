package api

import (
	"encoding/json"
	"net/http"
	"strings"
)

// AuthHandler handles authentication requests.
type AuthHandler struct {
	tenantStore TenantStore
}

// NewAuthHandler creates a new auth handler.
func NewAuthHandler(tenantStore TenantStore) *AuthHandler {
	return &AuthHandler{
		tenantStore: tenantStore,
	}
}

// LoginRequest represents a login request.
type LoginRequest struct {
	APIKey string `json:"api_key"`
}

// LoginResponse represents a login response.
type LoginResponse struct {
	Token    string `json:"token"`
	TenantID string `json:"tenant_id"`
}

// HandleLogin handles POST /api/auth/login.
func (h *AuthHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(req.APIKey) == "" {
		http.Error(w, "API key is required", http.StatusBadRequest)
		return
	}
	// Find tenant by API key
	tenants, err := h.tenantStore.List()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var tenant *Tenant
	for _, t := range tenants {
		if t.APIKey == req.APIKey {
			tenant = t
			break
		}
	}

	if tenant == nil {
		http.Error(w, "Invalid API key", http.StatusUnauthorized)
		return
	}

	// Generate token (simplified for testing)
	token := generateToken(tenant.ID)

	response := LoginResponse{
		Token:    token,
		TenantID: tenant.ID,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// HandleVerify handles POST /api/auth/verify.
func (h *AuthHandler) HandleVerify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "Authorization header required", http.StatusUnauthorized)
		return
	}

	// Extract token from "Bearer <token>"
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		http.Error(w, "Invalid authorization header", http.StatusUnauthorized)
		return
	}

	token := parts[1]

	// Verify token format (simplified: "token_<tenant_id>")
	if !strings.HasPrefix(token, "token_") {
		http.Error(w, "Invalid token", http.StatusUnauthorized)
		return
	}

	tenantID := strings.TrimPrefix(token, "token_")

	// Verify tenant exists
	_, err := h.tenantStore.Get(tenantID)
	if err != nil {
		http.Error(w, "Invalid token", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"valid":  "true",
		"tenant": tenantID,
	})
}

// RegisterRoutes registers auth routes.
func (h *AuthHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/auth/login", h.HandleLogin)
	mux.HandleFunc("/api/auth/verify", h.HandleVerify)
}

func generateToken(tenantID string) string {
	return "token_" + tenantID
}
