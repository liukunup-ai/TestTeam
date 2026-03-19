package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"
)

// Role represents a user role in the system.
type Role string

const (
	// RoleSuperAdmin has full system access across all tenants.
	RoleSuperAdmin Role = "super_admin"
	// RoleTenantAdmin has full access within a tenant.
	RoleTenantAdmin Role = "tenant_admin"
	// RoleProjectAdmin has full access within a project.
	RoleProjectAdmin Role = "project_admin"
	// RoleTestEngineer can create and run tests.
	RoleTestEngineer Role = "test_engineer"
	// RoleViewer has read-only access.
	RoleViewer Role = "viewer"
)

// Resource represents a resource type that can be accessed.
type Resource string

const (
	// ResourceTenant represents tenant management.
	ResourceTenant Resource = "tenant"
	// ResourceUser represents user management.
	ResourceUser Resource = "user"
	// ResourceRole represents role management.
	ResourceRole Resource = "role"
	// ResourceProject represents project management.
	ResourceProject Resource = "project"
	// ResourceTestCase represents test case management.
	ResourceTestCase Resource = "test_case"
	// ResourceTestExecution represents test execution.
	ResourceTestExecution Resource = "test_execution"
	// ResourceDefect represents defect management.
	ResourceDefect Resource = "defect"
	// ResourceChannel represents IM channel management.
	ResourceChannel Resource = "channel"
	// ResourceAuditLog represents audit log access.
	ResourceAuditLog Resource = "audit_log"
	// ResourceSettings represents system settings.
	ResourceSettings Resource = "settings"
)

// Action represents an action that can be performed on a resource.
type Action string

const (
	// ActionCreate represents create permission.
	ActionCreate Action = "create"
	// ActionRead represents read permission.
	ActionRead Action = "read"
	// ActionUpdate represents update permission.
	ActionUpdate Action = "update"
	// ActionDelete represents delete permission.
	ActionDelete Action = "delete"
)

// Permission represents a permission tuple.
type Permission struct {
	Resource Resource
	Action   Action
}

// RolePermissions defines which permissions each role has.
var RolePermissions = map[Role][]Permission{
	RoleSuperAdmin: {
		// Full access to all resources
		{ResourceTenant, ActionCreate},
		{ResourceTenant, ActionRead},
		{ResourceTenant, ActionUpdate},
		{ResourceTenant, ActionDelete},
		{ResourceUser, ActionCreate},
		{ResourceUser, ActionRead},
		{ResourceUser, ActionUpdate},
		{ResourceUser, ActionDelete},
		{ResourceRole, ActionCreate},
		{ResourceRole, ActionRead},
		{ResourceRole, ActionUpdate},
		{ResourceRole, ActionDelete},
		{ResourceProject, ActionCreate},
		{ResourceProject, ActionRead},
		{ResourceProject, ActionUpdate},
		{ResourceProject, ActionDelete},
		{ResourceTestCase, ActionCreate},
		{ResourceTestCase, ActionRead},
		{ResourceTestCase, ActionUpdate},
		{ResourceTestCase, ActionDelete},
		{ResourceTestExecution, ActionCreate},
		{ResourceTestExecution, ActionRead},
		{ResourceTestExecution, ActionUpdate},
		{ResourceTestExecution, ActionDelete},
		{ResourceDefect, ActionCreate},
		{ResourceDefect, ActionRead},
		{ResourceDefect, ActionUpdate},
		{ResourceDefect, ActionDelete},
		{ResourceChannel, ActionCreate},
		{ResourceChannel, ActionRead},
		{ResourceChannel, ActionUpdate},
		{ResourceChannel, ActionDelete},
		{ResourceAuditLog, ActionRead},
		{ResourceSettings, ActionCreate},
		{ResourceSettings, ActionRead},
		{ResourceSettings, ActionUpdate},
		{ResourceSettings, ActionDelete},
	},
	RoleTenantAdmin: {
		// Full tenant access
		{ResourceUser, ActionCreate},
		{ResourceUser, ActionRead},
		{ResourceUser, ActionUpdate},
		{ResourceUser, ActionDelete},
		{ResourceRole, ActionCreate},
		{ResourceRole, ActionRead},
		{ResourceRole, ActionUpdate},
		// Cannot delete roles
		{ResourceProject, ActionCreate},
		{ResourceProject, ActionRead},
		{ResourceProject, ActionUpdate},
		{ResourceProject, ActionDelete},
		{ResourceTestCase, ActionCreate},
		{ResourceTestCase, ActionRead},
		{ResourceTestCase, ActionUpdate},
		{ResourceTestCase, ActionDelete},
		{ResourceTestExecution, ActionCreate},
		{ResourceTestExecution, ActionRead},
		{ResourceTestExecution, ActionUpdate},
		{ResourceTestExecution, ActionDelete},
		{ResourceDefect, ActionCreate},
		{ResourceDefect, ActionRead},
		{ResourceDefect, ActionUpdate},
		{ResourceDefect, ActionDelete},
		{ResourceChannel, ActionCreate},
		{ResourceChannel, ActionRead},
		{ResourceChannel, ActionUpdate},
		{ResourceChannel, ActionDelete},
		{ResourceAuditLog, ActionRead},
		{ResourceSettings, ActionRead},
		{ResourceSettings, ActionUpdate},
	},
	RoleProjectAdmin: {
		// Project-level access
		{ResourceProject, ActionCreate},
		{ResourceProject, ActionRead},
		{ResourceProject, ActionUpdate},
		// Cannot delete projects
		{ResourceTestCase, ActionCreate},
		{ResourceTestCase, ActionRead},
		{ResourceTestCase, ActionUpdate},
		{ResourceTestCase, ActionDelete},
		{ResourceTestExecution, ActionCreate},
		{ResourceTestExecution, ActionRead},
		{ResourceTestExecution, ActionUpdate},
		{ResourceDefect, ActionCreate},
		{ResourceDefect, ActionRead},
		{ResourceDefect, ActionUpdate},
		{ResourceDefect, ActionDelete},
		{ResourceChannel, ActionRead},
		{ResourceChannel, ActionUpdate},
		{ResourceAuditLog, ActionRead},
	},
	RoleTestEngineer: {
		// Can work with tests and defects
		{ResourceTestCase, ActionCreate},
		{ResourceTestCase, ActionRead},
		{ResourceTestCase, ActionUpdate},
		{ResourceTestExecution, ActionCreate},
		{ResourceTestExecution, ActionRead},
		{ResourceTestExecution, ActionUpdate},
		{ResourceDefect, ActionCreate},
		{ResourceDefect, ActionRead},
		{ResourceDefect, ActionUpdate},
		{ResourceProject, ActionRead},
	},
	RoleViewer: {
		// Read-only access
		{ResourceProject, ActionRead},
		{ResourceTestCase, ActionRead},
		{ResourceTestExecution, ActionRead},
		{ResourceDefect, ActionRead},
		{ResourceChannel, ActionRead},
		{ResourceAuditLog, ActionRead},
	},
}

// Context keys for RBAC.
const (
	RolesKey contextKey = "roles"
)

// HasPermission checks if a role has the specified permission.
func HasPermission(role Role, resource Resource, action Action) bool {
	permissions, ok := RolePermissions[role]
	if !ok {
		return false
	}

	for _, perm := range permissions {
		if perm.Resource == resource && perm.Action == action {
			return true
		}
	}

	return false
}

// HasAnyRole checks if the user has any of the specified roles.
func HasAnyRole(userRoles []Role, allowedRoles ...Role) bool {
	roleSet := make(map[Role]bool)
	for _, r := range userRoles {
		roleSet[r] = true
	}

	// SuperAdmin has access to everything
	for _, r := range userRoles {
		if r == RoleSuperAdmin {
			return true
		}
	}
	// SuperAdmin has access to everything
	for _, r := range userRoles {
		if r == RoleSuperAdmin {
			return true
		}
	}

	for _, role := range allowedRoles {
		if roleSet[role] {
			return true
		}
	}

	return false
}

// HasAllRoles checks if the user has all of the specified roles.
func HasAllRoles(userRoles []Role, requiredRoles ...Role) bool {
	roleSet := make(map[Role]bool)
	for _, r := range userRoles {
		roleSet[r] = true
	}

	for _, role := range requiredRoles {
		if !roleSet[role] {
			return false
		}
	}

	return true
}

// GetRoles extracts roles from the context.
func GetRoles(ctx context.Context) ([]Role, bool) {
	roles, ok := ctx.Value(RolesKey).([]Role)
	return roles, ok
}

// HasPermissionFromContext checks if the user in context has permission.
func HasPermissionFromContext(ctx context.Context, resource Resource, action Action) bool {
	roles, ok := GetRoles(ctx)
	if !ok || len(roles) == 0 {
		return false
	}

	// SuperAdmin has access to everything
	if HasAnyRole(roles, RoleSuperAdmin) {
		return true
	}

	// Check if any of the user's roles has the permission
	for _, role := range roles {
		if HasPermission(role, resource, action) {
			return true
		}
	}

	return false
}

// RBACMiddleware handles role-based access control.
type RBACMiddleware struct {
	// Optional: Define required roles per path
	roleMap map[string][]Role
}

// NewRBACMiddleware creates a new RBAC middleware.
func NewRBACMiddleware() *RBACMiddleware {
	return &RBACMiddleware{
		roleMap: make(map[string][]Role),
	}
}

// RequireRole creates middleware that requires specific roles for a path.
func (m *RBACMiddleware) RequireRole(path string, roles ...Role) {
	m.roleMap[path] = roles
}

// Middleware returns the HTTP middleware handler.
func (m *RBACMiddleware) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		requiredRoles, hasRequirement := m.roleMap[path]

		if !hasRequirement {
			// No role requirement for this path
			next.ServeHTTP(w, r)
			return
		}

		// Get user roles from context (set by JWT middleware)
		userRoles, ok := GetRoles(r.Context())
		if !ok || len(userRoles) == 0 {
			http.Error(w, "No roles found in token", http.StatusForbidden)
			return
		}

		// Check if user has any of the required roles
		// SuperAdmin bypasses all role requirements
		if !HasAnyRole(userRoles, RoleSuperAdmin) && !HasAnyRole(userRoles, requiredRoles...) {
			http.Error(w, "Insufficient permissions", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// RequirePermission creates middleware that requires specific permission.
func RequirePermission(resource Resource, action Action) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !HasPermissionFromContext(r.Context(), resource, action) {
				http.Error(w, fmt.Sprintf("Permission denied: %s %s", action, resource), http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireRoles creates middleware that requires specific roles.
func RequireRoles(roles ...Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userRoles, ok := GetRoles(r.Context())
			if !ok || len(userRoles) == 0 {
				http.Error(w, "No roles found in token", http.StatusForbidden)
				return
			}
			// SuperAdmin bypasses all role requirements
		if !HasAnyRole(userRoles, RoleSuperAdmin) && !HasAnyRole(userRoles, roles...) {
			http.Error(w, "Insufficient permissions", http.StatusForbidden)
			return
		}

			next.ServeHTTP(w, r)
		})
	}
}

// ParseRoles parses a comma-separated string of roles into Role slice.
func ParseRoles(rolesStr string) []Role {
	if strings.TrimSpace(rolesStr) == "" {
		return nil
	}

	parts := strings.Split(rolesStr, ",")
	roles := make([]Role, 0, len(parts))

	for _, part := range parts {
		role := Role(strings.TrimSpace(part))
		// Validate role
		switch role {
		case RoleSuperAdmin, RoleTenantAdmin, RoleProjectAdmin, RoleTestEngineer, RoleViewer:
			roles = append(roles, role)
		}
	}

	return roles
}

// String returns the string representation of roles.
func (r Role) String() string {
	return string(r)
}

// String returns the string representation of a permission.
func (p Permission) String() string {
	return fmt.Sprintf("%s:%s", p.Resource, p.Action)
}

// GetAllowedActions returns all allowed actions for a role on a resource.
func GetAllowedActions(role Role, resource Resource) []Action {
	permissions, ok := RolePermissions[role]
	if !ok {
		return nil
	}

	actionSet := make(map[Action]bool)
	var actions []Action

	for _, perm := range permissions {
		if perm.Resource == resource && !actionSet[perm.Action] {
			actionSet[perm.Action] = true
			actions = append(actions, perm.Action)
		}
	}

	return actions
}
