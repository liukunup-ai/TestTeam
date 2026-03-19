package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

// Tenant represents a tenant in the system.
type Tenant struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	APIKey    string `json:"api_key,omitempty"`
	CreatedAt string `json:"created_at"`
}

// TenantStore defines the interface for tenant storage.
type TenantStore interface {
	Create(tenant *Tenant) error
	Get(id string) (*Tenant, error)
	Update(tenant *Tenant) error
	Delete(id string) error
	List() ([]*Tenant, error)
}

// InMemoryTenantStore is an in-memory implementation of TenantStore.
type InMemoryTenantStore struct {
	tenants map[string]*Tenant
}

func NewInMemoryTenantStore() *InMemoryTenantStore {
	return &InMemoryTenantStore{
		tenants: make(map[string]*Tenant),
	}
}

func (s *InMemoryTenantStore) Create(tenant *Tenant) error {
	if tenant.ID == "" {
		tenant.ID = uuid.New().String()
	}
	if tenant.APIKey == "" {
		tenant.APIKey = generateAPIKey(tenant.ID)
	}
	s.tenants[tenant.ID] = tenant
	return nil
}

func (s *InMemoryTenantStore) Get(id string) (*Tenant, error) {
	tenant, ok := s.tenants[id]
	if !ok {
		return nil, fmt.Errorf("tenant not found")
	}
	return tenant, nil
}

func (s *InMemoryTenantStore) Update(tenant *Tenant) error {
	if _, ok := s.tenants[tenant.ID]; !ok {
		return fmt.Errorf("tenant not found")
	}
	s.tenants[tenant.ID] = tenant
	return nil
}

func (s *InMemoryTenantStore) Delete(id string) error {
	if _, ok := s.tenants[id]; !ok {
		return fmt.Errorf("tenant not found")
	}
	delete(s.tenants, id)
	return nil
}

func (s *InMemoryTenantStore) List() ([]*Tenant, error) {
	tenants := make([]*Tenant, 0, len(s.tenants))
	for _, tenant := range s.tenants {
		tenants = append(tenants, tenant)
	}
	return tenants, nil
}

func generateAPIKey(tenantID string) string {
	return fmt.Sprintf("sk_%s_%s", tenantID[:8], uuid.New().String()[:8])
}

// TenantHandler handles tenant API requests.
type TenantHandler struct {
	store TenantStore
}

// NewTenantHandler creates a new tenant handler.
func NewTenantHandler(store TenantStore) *TenantHandler {
	return &TenantHandler{
		store: store,
	}
}

// CreateTenant handles POST /api/tenants.
func (h *TenantHandler) CreateTenant(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(req.Name) == "" {
		http.Error(w, "Name is required", http.StatusBadRequest)
		return
	}

	tenant := &Tenant{
		Name:      req.Name,
		CreatedAt: "2024-01-01T00:00:00Z",
	}

	if err := h.store.Create(tenant); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(tenant)
}

// GetTenant handles GET /api/tenants/:id.
func (h *TenantHandler) GetTenant(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := extractID(r.URL.Path)
	if id == "" {
		http.Error(w, "Tenant ID required", http.StatusBadRequest)
		return
	}

	tenant, err := h.store.Get(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tenant)
}

// UpdateTenant handles PUT /api/tenants/:id.
func (h *TenantHandler) UpdateTenant(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := extractID(r.URL.Path)
	if id == "" {
		http.Error(w, "Tenant ID required", http.StatusBadRequest)
		return
	}

	existing, err := h.store.Get(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(req.Name) != "" {
		existing.Name = req.Name
	}

	if err := h.store.Update(existing); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(existing)
}

// DeleteTenant handles DELETE /api/tenants/:id.
func (h *TenantHandler) DeleteTenant(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := extractID(r.URL.Path)
	if id == "" {
		http.Error(w, "Tenant ID required", http.StatusBadRequest)
		return
	}

	if err := h.store.Delete(id); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

w.WriteHeader(http.StatusNoContent)
}

// ListTenants handles GET /api/tenants.
func (h *TenantHandler) ListTenants(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	tenants, err := h.store.List()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tenants)
}

// RegisterRoutes registers tenant routes.
func (h *TenantHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/tenants", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.ListTenants(w, r)
		case http.MethodPost:
			h.CreateTenant(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/tenants/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.GetTenant(w, r)
		case http.MethodPut:
			h.UpdateTenant(w, r)
		case http.MethodDelete:
			h.DeleteTenant(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
}

func extractID(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) >= 3 {
		return parts[len(parts)-1]
	}
	return ""
}
