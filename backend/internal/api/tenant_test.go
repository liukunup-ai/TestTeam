package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestInMemoryTenantStore_Create(t *testing.T) {
	store := NewInMemoryTenantStore()

	tenant := &Tenant{
		Name:      "Test Tenant",
		CreatedAt: "2024-01-01T00:00:00Z",
	}

	err := store.Create(tenant)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	if tenant.ID == "" {
		t.Error("expected tenant ID to be set")
	}

	if tenant.APIKey == "" {
		t.Error("expected API key to be generated")
	}

	retrieved, err := store.Get(tenant.ID)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if retrieved.Name != tenant.Name {
		t.Errorf("expected name %s, got %s", tenant.Name, retrieved.Name)
	}
}

func TestInMemoryTenantStore_Get_NotFound(t *testing.T) {
	store := NewInMemoryTenantStore()

	_, err := store.Get("nonexistent-id")
	if err == nil {
		t.Error("expected error for nonexistent tenant")
	}
}

func TestInMemoryTenantStore_Update(t *testing.T) {
	store := NewInMemoryTenantStore()

	tenant := &Tenant{
		Name:      "Original Name",
		CreatedAt: "2024-01-01T00:00:00Z",
	}
	_ = store.Create(tenant)

	tenant.Name = "Updated Name"
	err := store.Update(tenant)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	retrieved, _ := store.Get(tenant.ID)
	if retrieved.Name != "Updated Name" {
		t.Errorf("expected name 'Updated Name', got '%s'", retrieved.Name)
	}
}

func TestInMemoryTenantStore_Delete(t *testing.T) {
	store := NewInMemoryTenantStore()

	tenant := &Tenant{Name: "To Delete"}
	_ = store.Create(tenant)

	err := store.Delete(tenant.ID)
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	_, err = store.Get(tenant.ID)
	if err == nil {
		t.Error("expected error after deletion")
	}
}

func TestInMemoryTenantStore_List(t *testing.T) {
	store := NewInMemoryTenantStore()

	_ = store.Create(&Tenant{Name: "Tenant 1"})
	_ = store.Create(&Tenant{Name: "Tenant 2"})
	_ = store.Create(&Tenant{Name: "Tenant 3"})

	tenants, err := store.List()
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}

	if len(tenants) != 3 {
		t.Errorf("expected 3 tenants, got %d", len(tenants))
	}
}

func TestTenantHandler_CreateTenant(t *testing.T) {
	store := NewInMemoryTenantStore()
	handler := NewTenantHandler(store)

	body := []byte(`{"name":"New Tenant"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/tenants", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.CreateTenant(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var tenant Tenant
	if err := json.Unmarshal(w.Body.Bytes(), &tenant); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if tenant.Name != "New Tenant" {
		t.Errorf("expected name 'New Tenant', got '%s'", tenant.Name)
	}

	if tenant.ID == "" {
		t.Error("expected tenant ID to be set")
	}
}

func TestTenantHandler_CreateTenant_InvalidBody(t *testing.T) {
	store := NewInMemoryTenantStore()
	handler := NewTenantHandler(store)

	req := httptest.NewRequest(http.MethodPost, "/api/tenants", bytes.NewReader([]byte("invalid")))
	w := httptest.NewRecorder()

	handler.CreateTenant(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestTenantHandler_CreateTenant_EmptyName(t *testing.T) {
	store := NewInMemoryTenantStore()
	handler := NewTenantHandler(store)

	body := []byte(`{"name":""}`)
	req := httptest.NewRequest(http.MethodPost, "/api/tenants", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.CreateTenant(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestTenantHandler_GetTenant(t *testing.T) {
	store := NewInMemoryTenantStore()
	tenant := &Tenant{Name: "Test Tenant"}
	_ = store.Create(tenant)
	handler := NewTenantHandler(store)

	req := httptest.NewRequest(http.MethodGet, "/api/tenants/"+tenant.ID, nil)
	w := httptest.NewRecorder()

	handler.GetTenant(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var result Tenant
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if result.Name != "Test Tenant" {
		t.Errorf("expected name 'Test Tenant', got '%s'", result.Name)
	}
}

func TestTenantHandler_GetTenant_NotFound(t *testing.T) {
	store := NewInMemoryTenantStore()
	handler := NewTenantHandler(store)

	req := httptest.NewRequest(http.MethodGet, "/api/tenants/nonexistent", nil)
	w := httptest.NewRecorder()

	handler.GetTenant(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}

func TestTenantHandler_UpdateTenant(t *testing.T) {
	store := NewInMemoryTenantStore()
	tenant := &Tenant{Name: "Original Name"}
	_ = store.Create(tenant)
	handler := NewTenantHandler(store)

	body := []byte(`{"name":"Updated Name"}`)
	req := httptest.NewRequest(http.MethodPut, "/api/tenants/"+tenant.ID, bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.UpdateTenant(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var result Tenant
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if result.Name != "Updated Name" {
		t.Errorf("expected name 'Updated Name', got '%s'", result.Name)
	}
}

func TestTenantHandler_DeleteTenant(t *testing.T) {
	store := NewInMemoryTenantStore()
	tenant := &Tenant{Name: "To Delete"}
	_ = store.Create(tenant)
	handler := NewTenantHandler(store)

	req := httptest.NewRequest(http.MethodDelete, "/api/tenants/"+tenant.ID, nil)
	w := httptest.NewRecorder()

	handler.DeleteTenant(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("expected status %d, got %d", http.StatusNoContent, w.Code)
	}

	// Verify deletion
	_, err := store.Get(tenant.ID)
	if err == nil {
		t.Error("expected tenant to be deleted")
	}
}

func TestTenantHandler_ListTenants(t *testing.T) {
	store := NewInMemoryTenantStore()
	_ = store.Create(&Tenant{Name: "Tenant 1"})
	_ = store.Create(&Tenant{Name: "Tenant 2"})
	handler := NewTenantHandler(store)

	req := httptest.NewRequest(http.MethodGet, "/api/tenants", nil)
	w := httptest.NewRecorder()

	handler.ListTenants(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var tenants []Tenant
	if err := json.Unmarshal(w.Body.Bytes(), &tenants); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if len(tenants) != 2 {
		t.Errorf("expected 2 tenants, got %d", len(tenants))
	}
}

func TestTenantHandler_MethodNotAllowed(t *testing.T) {
	store := NewInMemoryTenantStore()
	handler := NewTenantHandler(store)

	// Test POST on GET-only endpoint
	req := httptest.NewRequest(http.MethodPost, "/api/tenants", nil)
	w := httptest.NewRecorder()

	handler.ListTenants(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status %d, got %d", http.StatusMethodNotAllowed, w.Code)
	}
}

// Authentication flow tests

func TestAuthHandler_HandleLogin(t *testing.T) {
	store := NewInMemoryTenantStore()
	tenant := &Tenant{Name: "Test Tenant"}
	_ = store.Create(tenant)
	handler := NewAuthHandler(store)

	body := []byte(`{"api_key":"` + tenant.APIKey + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.HandleLogin(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response LoginResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if response.Token == "" {
		t.Error("expected token to be set")
	}

	if response.TenantID != tenant.ID {
		t.Errorf("expected tenant ID %s, got %s", tenant.ID, response.TenantID)
	}
}

func TestAuthHandler_HandleLogin_InvalidAPIKey(t *testing.T) {
	store := NewInMemoryTenantStore()
	handler := NewAuthHandler(store)

	body := []byte(`{"api_key":"invalid-key"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.HandleLogin(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestAuthHandler_HandleLogin_EmptyAPIKey(t *testing.T) {
	store := NewInMemoryTenantStore()
	handler := NewAuthHandler(store)

	body := []byte(`{"api_key":""}`)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.HandleLogin(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestAuthHandler_HandleVerify(t *testing.T) {
	store := NewInMemoryTenantStore()
	tenant := &Tenant{Name: "Test Tenant"}
	_ = store.Create(tenant)
	handler := NewAuthHandler(store)

	token := generateToken(tenant.ID)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/verify", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	handler.HandleVerify(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestAuthHandler_HandleVerify_MissingHeader(t *testing.T) {
	store := NewInMemoryTenantStore()
	handler := NewAuthHandler(store)

	req := httptest.NewRequest(http.MethodPost, "/api/auth/verify", nil)
	w := httptest.NewRecorder()

	handler.HandleVerify(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestAuthHandler_HandleVerify_InvalidToken(t *testing.T) {
	store := NewInMemoryTenantStore()
	handler := NewAuthHandler(store)

	req := httptest.NewRequest(http.MethodPost, "/api/auth/verify", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")
	w := httptest.NewRecorder()

	handler.HandleVerify(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestAuthHandler_HandleVerify_BadAuthFormat(t *testing.T) {
	store := NewInMemoryTenantStore()
	handler := NewAuthHandler(store)

	req := httptest.NewRequest(http.MethodPost, "/api/auth/verify", nil)
	req.Header.Set("Authorization", "InvalidFormat token")
	w := httptest.NewRecorder()

	handler.HandleVerify(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestAuthHandler_MethodNotAllowed(t *testing.T) {
	store := NewInMemoryTenantStore()
	handler := NewAuthHandler(store)

	req := httptest.NewRequest(http.MethodGet, "/api/auth/login", nil)
	w := httptest.NewRecorder()

	handler.HandleLogin(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status %d, got %d", http.StatusMethodNotAllowed, w.Code)
	}
}
