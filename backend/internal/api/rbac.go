package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/test-agent/backend/internal/middleware"
)

// UserRole represents a user's role assignment.
type UserRole struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	TenantID  string `json:"tenant_id,omitempty"`
	ProjectID string `json:"project_id,omitempty"`
	Role      string `json:"role"`
	CreatedAt string `json:"created_at"`
	CreatedBy string `json:"created_by,omitempty"`
}

// RoleDefinition represents a role definition.
type RoleDefinition struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

// UserRoleStore defines the interface for user role storage.
type UserRoleStore interface {
	Create(role *UserRole) error
	Get(id string) (*UserRole, error)
	GetByUserID(userID string) ([]*UserRole, error)
	GetByTenantID(tenantID string) ([]*UserRole, error)
	Update(role *UserRole) error
	Delete(id string) error
}

// InMemoryUserRoleStore is an in-memory implementation of UserRoleStore.
type InMemoryUserRoleStore struct {
	roles      map[string]*UserRole
	byUserID   map[string][]*UserRole
	byTenantID map[string][]*UserRole
}

// NewInMemoryUserRoleStore creates a new in-memory user role store.
func NewInMemoryUserRoleStore() *InMemoryUserRoleStore {
	return &InMemoryUserRoleStore{
		roles:      make(map[string]*UserRole),
		byUserID:   make(map[string][]*UserRole),
		byTenantID: make(map[string][]*UserRole),
	}
}

func (s *InMemoryUserRoleStore) Create(role *UserRole) error {
	if role.ID == "" {
		role.ID = uuid.New().String()
	}
	if role.CreatedAt == "" {
		role.CreatedAt = "2024-01-01T00:00:00Z"
	}
	s.roles[role.ID] = role
	s.byUserID[role.UserID] = append(s.byUserID[role.UserID], role)
	if role.TenantID != "" {
		s.byTenantID[role.TenantID] = append(s.byTenantID[role.TenantID], role)
	}
	return nil
}

func (s *InMemoryUserRoleStore) Get(id string) (*UserRole, error) {
	role, ok := s.roles[id]
	if !ok {
		return nil, fmt.Errorf("role not found")
	}
	return role, nil
}

func (s *InMemoryUserRoleStore) GetByUserID(userID string) ([]*UserRole, error) {
	return s.byUserID[userID], nil
}

func (s *InMemoryUserRoleStore) GetByTenantID(tenantID string) ([]*UserRole, error) {
	return s.byTenantID[tenantID], nil
}

func (s *InMemoryUserRoleStore) Update(role *UserRole) error {
	if _, ok := s.roles[role.ID]; !ok {
		return fmt.Errorf("role not found")
	}
	s.roles[role.ID] = role
	return nil
}

func (s *InMemoryUserRoleStore) Delete(id string) error {
	if _, ok := s.roles[id]; !ok {
		return fmt.Errorf("role not found")
	}
	delete(s.roles, id)
	return nil
}

// RBACHandler handles RBAC API requests.
type RBACHandler struct {
	roleStore UserRoleStore
}

// NewRBACHandler creates a new RBAC handler.
func NewRBACHandler(store UserRoleStore) *RBACHandler {
	return &RBACHandler{
		roleStore: store,
	}
}

// HandleAssignRole handles POST /api/rbac/roles.
func (h *RBACHandler) HandleAssignRole(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		UserID    string `json:"user_id"`
		TenantID  string `json:"tenant_id,omitempty"`
		ProjectID string `json:"project_id,omitempty"`
		Role      string `json:"role"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(req.UserID) == "" {
		http.Error(w, "user_id is required", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(req.Role) == "" {
		http.Error(w, "role is required", http.StatusBadRequest)
		return
	}

	// Validate role
	validRoles := map[string]bool{
		string(middleware.RoleSuperAdmin):   true,
		string(middleware.RoleTenantAdmin):  true,
		string(middleware.RoleProjectAdmin): true,
		string(middleware.RoleTestEngineer): true,
		string(middleware.RoleViewer):       true,
	}

	if !validRoles[req.Role] {
		http.Error(w, "Invalid role", http.StatusBadRequest)
		return
	}

	role := &UserRole{
		UserID:    req.UserID,
		TenantID:  req.TenantID,
		ProjectID: req.ProjectID,
		Role:      req.Role,
	}

	if err := h.roleStore.Create(role); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(role)
}

// HandleGetUserRoles handles GET /api/rbac/users/:userId/roles.
func (h *RBACHandler) HandleGetUserRoles(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID := extractID(r.URL.Path)
	if userID == "" {
		http.Error(w, "User ID required", http.StatusBadRequest)
		return
	}

	roles, err := h.roleStore.GetByUserID(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(roles)
}

// HandleGetTenantRoles handles GET /api/rbac/tenants/:tenantId/roles.
func (h *RBACHandler) HandleGetTenantRoles(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	tenantID := extractID(r.URL.Path)
	if tenantID == "" {
		http.Error(w, "Tenant ID required", http.StatusBadRequest)
		return
	}

	roles, err := h.roleStore.GetByTenantID(tenantID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(roles)
}

// HandleDeleteRole handles DELETE /api/rbac/roles/:id.
func (h *RBACHandler) HandleDeleteRole(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := extractID(r.URL.Path)
	if id == "" {
		http.Error(w, "Role ID required", http.StatusBadRequest)
		return
	}

	if err := h.roleStore.Delete(id); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// HandleCheckPermission handles POST /api/rbac/check.
func (h *RBACHandler) HandleCheckPermission(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		UserID   string `json:"user_id"`
		Resource string `json:"resource"`
		Action   string `json:"action"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(req.UserID) == "" {
		http.Error(w, "user_id is required", http.StatusBadRequest)
		return
	}

	// Get user roles
	roles, err := h.roleStore.GetByUserID(req.UserID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if len(roles) == 0 {
		http.Error(w, "User has no roles", http.StatusForbidden)
		return
	}

	// Extract role types
	userRoles := make([]middleware.Role, len(roles))
	for i, role := range roles {
		userRoles[i] = middleware.Role(role.Role)
	}

	resource := middleware.Resource(req.Resource)
	action := middleware.Action(req.Action)

	// Check if any role has permission
	hasPermission := middleware.HasAnyRole(userRoles, middleware.RoleSuperAdmin)
	if !hasPermission {
		for _, role := range userRoles {
			if middleware.HasPermission(role, resource, action) {
				hasPermission = true
				break
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{
		"allowed": hasPermission,
	})
}

// HandleGetRoleDefinitions handles GET /api/rbac/definitions.
func (h *RBACHandler) HandleGetRoleDefinitions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	definitions := []RoleDefinition{
		{
			Name:        string(middleware.RoleSuperAdmin),
			Description: "Full system access across all tenants",
			Permissions: []string{"*"},
		},
		{
			Name:        string(middleware.RoleTenantAdmin),
			Description: "Full access within a tenant",
			Permissions: []string{"tenant:*", "user:*", "role:create", "role:read", "role:update", "project:*", "test_case:*", "test_execution:*", "defect:*", "channel:*", "audit_log:read", "settings:read", "settings:update"},
		},
		{
			Name:        string(middleware.RoleProjectAdmin),
			Description: "Full access within a project",
			Permissions: []string{"project:create", "project:read", "project:update", "test_case:*", "test_execution:*", "defect:*", "channel:read", "channel:update", "audit_log:read"},
		},
		{
			Name:        string(middleware.RoleTestEngineer),
			Description: "Can create and run tests",
			Permissions: []string{"test_case:create", "test_case:read", "test_case:update", "test_execution:create", "test_execution:read", "test_execution:update", "defect:create", "defect:read", "defect:update", "project:read"},
		},
		{
			Name:        string(middleware.RoleViewer),
			Description: "Read-only access",
			Permissions: []string{"project:read", "test_case:read", "test_execution:read", "defect:read", "channel:read", "audit_log:read"},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(definitions)
}

// RegisterRoutes registers RBAC routes.
func (h *RBACHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/rbac/roles", h.HandleAssignRole)
	mux.HandleFunc("/api/rbac/check", h.HandleCheckPermission)
	mux.HandleFunc("/api/rbac/definitions", h.HandleGetRoleDefinitions)
	mux.HandleFunc("/api/rbac/users/", h.HandleGetUserRoles)
	mux.HandleFunc("/api/rbac/tenants/", h.HandleGetTenantRoles)
	mux.HandleFunc("/api/rbac/roles/", h.HandleDeleteRole)
}
