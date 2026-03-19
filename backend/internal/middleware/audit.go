package middleware

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// AuditActionType represents the type of operation being audited.
type AuditActionType string

const (
	// AuditActionCreate represents a create operation.
	AuditActionCreate AuditActionType = "create"
	// AuditActionRead represents a read operation.
	AuditActionRead AuditActionType = "read"
	// AuditActionUpdate represents an update operation.
	AuditActionUpdate AuditActionType = "update"
	// AuditActionDelete represents a delete operation.
	AuditActionDelete AuditActionType = "delete"
)

// AuditResult represents the outcome of an audited operation.
type AuditResult string

const (
	// ResultSuccess indicates the operation was successful.
	ResultSuccess AuditResult = "success"
	// ResultFailure indicates the operation failed.
	ResultFailure AuditResult = "failure"
)

// AuditLog represents a single audit log entry.
type AuditLog struct {
	ID         string          `json:"id"`
	Timestamp  time.Time       `json:"timestamp"`
	TenantID   string          `json:"tenant_id"`
	UserID     string          `json:"user_id"`
	Action     AuditActionType `json:"action"`
	Resource   string          `json:"resource"`
	ResourceID string          `json:"resource_id,omitempty"`
	Result     AuditResult     `json:"result"`
	Details    string          `json:"details,omitempty"`
	IP         string          `json:"ip,omitempty"`
	Method     string          `json:"method"`
	Path       string          `json:"path"`
	StatusCode int             `json:"status_code"`
}

// AuditLogStore provides in-memory storage for audit logs.
type AuditLogStore struct {
	logs map[string][]AuditLog // keyed by tenant_id
	mu   sync.RWMutex
}

// NewAuditLogStore creates a new in-memory audit log store.
func NewAuditLogStore() *AuditLogStore {
	return &AuditLogStore{
		logs: make(map[string][]AuditLog),
	}
}

// Add adds an audit log entry.
func (s *AuditLogStore) Add(log AuditLog) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Keep only last 10000 entries per tenant to prevent memory issues
	maxEntries := 10000
	tenantLogs := s.logs[log.TenantID]
	if len(tenantLogs) >= maxEntries {
		// Remove oldest entries
		s.logs[log.TenantID] = tenantLogs[len(tenantLogs)-maxEntries+1:]
	}
	s.logs[log.TenantID] = append(s.logs[log.TenantID], log)
}

// GetByTenant retrieves audit logs for a specific tenant.
func (s *AuditLogStore) GetByTenant(tenantID string, limit, offset int) []AuditLog {
	s.mu.RLock()
	defer s.mu.RUnlock()

	logs := s.logs[tenantID]
	if offset >= len(logs) {
		return []AuditLog{}
	}

	end := offset + limit
	if end > len(logs) {
		end = len(logs)
	}

	// Return in reverse chronological order
	result := make([]AuditLog, end-offset)
	for i := offset; i < end; i++ {
		result[end-i-1] = logs[len(logs)-1-i]
	}
	return result
}

// GetByUser retrieves audit logs for a specific user within a tenant.
func (s *AuditLogStore) GetByUser(tenantID, userID string, limit, offset int) []AuditLog {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var userLogs []AuditLog
	for i := len(s.logs[tenantID]) - 1; i >= 0; i-- {
		if len(userLogs) >= limit+offset {
			break
		}
		if s.logs[tenantID][i].UserID == userID {
			userLogs = append(userLogs, s.logs[tenantID][i])
		}
	}

	if offset >= len(userLogs) {
		return []AuditLog{}
	}

	end := offset + limit
	if end > len(userLogs) {
		end = len(userLogs)
	}

	return userLogs[offset:end]
}

// GetByResource retrieves audit logs for a specific resource.
func (s *AuditLogStore) GetByResource(tenantID, resource, resourceID string, limit, offset int) []AuditLog {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var resourceLogs []AuditLog
	for i := len(s.logs[tenantID]) - 1; i >= 0; i-- {
		if len(resourceLogs) >= limit+offset {
			break
		}
		log := s.logs[tenantID][i]
		if log.Resource == resource && (resourceID == "" || log.ResourceID == resourceID) {
			resourceLogs = append(resourceLogs, log)
		}
	}

	if offset >= len(resourceLogs) {
		return []AuditLog{}
	}

	end := offset + limit
	if end > len(resourceLogs) {
		end = len(resourceLogs)
	}

	return resourceLogs[offset:end]
}

// Count returns the total number of audit logs for a tenant.
func (s *AuditLogStore) Count(tenantID string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.logs[tenantID])
}

// AuditConfig holds the audit middleware configuration.
type AuditConfig struct {
	Store          *AuditLogStore
	SkipPaths      []string
	AllowedMethods []string // defaults to all if nil
}

// AuditMiddleware handles audit logging for HTTP requests.
type AuditMiddleware struct {
	config *AuditConfig
}

// NewAuditMiddleware creates a new audit middleware.
func NewAuditMiddleware(config *AuditConfig) *AuditMiddleware {
	if config.Store == nil {
		config.Store = NewAuditLogStore()
	}
	if config.AllowedMethods == nil {
		config.AllowedMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE"}
	}
	return &AuditMiddleware{
		config: config,
	}
}

// Middleware returns the HTTP middleware handler.
func (m *AuditMiddleware) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Skip paths that don't require auditing
		if m.shouldSkip(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}

		// Only audit allowed methods
		if !m.isAllowedMethod(r.Method) {
			next.ServeHTTP(w, r)
			return
		}

		// Extract tenant and user from context
		tenantID, _ := GetTenantID(r.Context())
		userID, _ := GetUserID(r.Context())

		// If no tenant, use default
		if tenantID == "" {
			tenantID = "default"
		}

		// Capture response status
		rw := &responseWriterWrapper{ResponseWriter: w, statusCode: http.StatusOK}

		// Process request
		startTime := time.Now()
		next.ServeHTTP(rw, r)
		duration := time.Since(startTime)

		// Determine action from HTTP method
		action := m.methodToAction(r.Method)

		// Determine result
		result := ResultSuccess
		if rw.statusCode >= 400 {
			result = ResultFailure
		}

		// Create audit log entry
		auditLog := AuditLog{
			ID:         fmt.Sprintf("audit-%d-%s", time.Now().UnixNano(), generateAuditID()),
			Timestamp:  startTime,
			TenantID:   tenantID,
			UserID:     userID,
			Action:     action,
			Resource:   m.extractResource(r.URL.Path),
			ResourceID: r.URL.Query().Get("id"),
			Result:     result,
			Method:     r.Method,
			Path:       r.URL.Path,
			StatusCode: rw.statusCode,
			IP:         getClientIP(r),
			Details:    fmt.Sprintf("duration: %v", duration),
		}

		// Store the log
		m.config.Store.Add(auditLog)
	})
}

// ServeHTTP implements http.Handler - for compatibility
func (m *AuditMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// This is a placeholder - the actual middleware wraps another handler
	// It's here to satisfy the http.Handler interface
	http.Error(w, "AuditMiddleware should be used as Middleware() wrapper", http.StatusInternalServerError)
}

// shouldSkip checks if the path should skip auditing.
func (m *AuditMiddleware) shouldSkip(path string) bool {
	for _, skipPath := range m.config.SkipPaths {
		if path == skipPath || hasPrefix(path, skipPath) {
			return true
		}
	}
	return false
}

// isAllowedMethod checks if the method should be audited.
func (m *AuditMiddleware) isAllowedMethod(method string) bool {
	for _, allowed := range m.config.AllowedMethods {
		if method == allowed {
			return true
		}
	}
	return false
}

// methodToAction converts HTTP method to audit action.
func (m *AuditMiddleware) methodToAction(method string) AuditActionType {
	switch method {
	case "POST":
		return AuditActionCreate
	case "GET":
		return AuditActionRead
	case "PUT", "PATCH":
		return AuditActionUpdate
	case "DELETE":
		return AuditActionDelete
	default:
		return AuditActionRead
	}
}

// extractResource extracts the resource type from the URL path.
func (m *AuditMiddleware) extractResource(path string) string {
	// Simple extraction: /api/v1/users -> users
	// /api/v1/tenants/123 -> tenants
	if len(path) == 0 {
		return "unknown"
	}

	parts := splitPath(path)
	if len(parts) < 2 {
		return "unknown"
	}

	// Return the last meaningful segment
	lastPart := parts[len(parts)-1]
	if lastPart == "" || lastPart == "api" || lastPart == "v1" {
		return "unknown"
	}

	return lastPart
}

// responseWriterWrapper wraps http.ResponseWriter to capture status code.
type responseWriterWrapper struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader captures the status code.
func (rw *responseWriterWrapper) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// GetAuditHandler returns an HTTP handler for querying audit logs.
func GetAuditHandler(store *AuditLogStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Get tenant from context
		tenantID, ok := GetTenantID(r.Context())
		if !ok || tenantID == "" {
			tenantID = "default"
		}

		// Parse query parameters
		limit := 50
		offset := 0
		userID := r.URL.Query().Get("user_id")
		resource := r.URL.Query().Get("resource")
		resourceID := r.URL.Query().Get("resource_id")

		if l := r.URL.Query().Get("limit"); l != "" {
			fmt.Sscanf(l, "%d", &limit)
		}
		if o := r.URL.Query().Get("offset"); o != "" {
			fmt.Sscanf(o, "%d", &offset)
		}

		// Validate limits
		if limit <= 0 || limit > 1000 {
			limit = 100
		}
		if offset < 0 {
			offset = 0
		}

		var logs []AuditLog

		// Filter by user if specified
		if userID != "" {
			logs = store.GetByUser(tenantID, userID, limit, offset)
		} else if resource != "" {
			logs = store.GetByResource(tenantID, resource, resourceID, limit, offset)
		} else {
			logs = store.GetByTenant(tenantID, limit, offset)
		}

		// Return response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"logs":      logs,
			"total":     store.Count(tenantID),
			"limit":     limit,
			"offset":    offset,
			"tenant_id": tenantID,
		})
	}
}

// Helper functions

func generateAuditID() string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, 8)
	for i := range b {
		b[i] = letters[(i*7)%len(letters)]
	}
	return string(b)
}

func hasPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

func splitPath(path string) []string {
	var parts []string
	var current []byte

	for i := 0; i < len(path); i++ {
		if path[i] == '/' {
			if len(current) > 0 {
				parts = append(parts, string(current))
				current = nil
			}
		} else {
			current = append(current, path[i])
		}
	}

	if len(current) > 0 {
		parts = append(parts, string(current))
	}

	return parts
}

func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header
	xff := r.Header.Get("X-Forwarded-For")
	if xff != "" {
		// Take the first IP in the chain
		for i := 0; i < len(xff); i++ {
			if xff[i] == ',' {
				return xff[:i]
			}
		}
		return xff
	}

	// Check X-Real-IP header
	xri := r.Header.Get("X-Real-IP")
	if xri != "" {
		return xri
	}

	// Fall back to RemoteAddr
	ip := r.RemoteAddr
	if idx := lastIndex(ip, ":"); idx != -1 {
		ip = ip[:idx]
	}
	return ip
}

func lastIndex(s string, sep string) int {
	for i := len(s) - 1; i >= 0; i-- {
		if i+len(sep) <= len(s) && s[i:i+len(sep)] == sep {
			return i
		}
	}
	return -1
}
