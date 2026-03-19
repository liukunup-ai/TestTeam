package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHasPermission(t *testing.T) {
	tests := []struct {
		name     string
		role     Role
		resource Resource
		action   Action
		expected bool
	}{
		// SuperAdmin has all permissions
		{
			name:     "SuperAdmin can do anything",
			role:     RoleSuperAdmin,
			resource: ResourceTenant,
			action:   ActionCreate,
			expected: true,
		},
		{
			name:     "SuperAdmin can delete tenants",
			role:     RoleSuperAdmin,
			resource: ResourceTenant,
			action:   ActionDelete,
			expected: true,
		},

		// TenantAdmin permissions
		{
			name:     "TenantAdmin can create users",
			role:     RoleTenantAdmin,
			resource: ResourceUser,
			action:   ActionCreate,
			expected: true,
		},
		{
			name:     "TenantAdmin cannot delete roles",
			role:     RoleTenantAdmin,
			resource: ResourceRole,
			action:   ActionDelete,
			expected: false,
		},
		{
			name:     "TenantAdmin cannot delete tenants",
			role:     RoleTenantAdmin,
			resource: ResourceTenant,
			action:   ActionDelete,
			expected: false,
		},

		// ProjectAdmin permissions
		{
			name:     "ProjectAdmin can create projects",
			role:     RoleProjectAdmin,
			resource: ResourceProject,
			action:   ActionCreate,
			expected: true,
		},
		{
			name:     "ProjectAdmin cannot delete projects",
			role:     RoleProjectAdmin,
			resource: ResourceProject,
			action:   ActionDelete,
			expected: false,
		},
		{
			name:     "ProjectAdmin can create test cases",
			role:     RoleProjectAdmin,
			resource: ResourceTestCase,
			action:   ActionCreate,
			expected: true,
		},

		// TestEngineer permissions
		{
			name:     "TestEngineer can create test cases",
			role:     RoleTestEngineer,
			resource: ResourceTestCase,
			action:   ActionCreate,
			expected: true,
		},
		{
			name:     "TestEngineer cannot delete test cases",
			role:     RoleTestEngineer,
			resource: ResourceTestCase,
			action:   ActionDelete,
			expected: false,
		},
		{
			name:     "TestEngineer can create test executions",
			role:     RoleTestEngineer,
			resource: ResourceTestExecution,
			action:   ActionCreate,
			expected: true,
		},
		{
			name:     "TestEngineer cannot create projects",
			role:     RoleTestEngineer,
			resource: ResourceProject,
			action:   ActionCreate,
			expected: false,
		},

		// Viewer permissions
		{
			name:     "Viewer can read projects",
			role:     RoleViewer,
			resource: ResourceProject,
			action:   ActionRead,
			expected: true,
		},
		{
			name:     "Viewer cannot create projects",
			role:     RoleViewer,
			resource: ResourceProject,
			action:   ActionCreate,
			expected: false,
		},
		{
			name:     "Viewer cannot update projects",
			role:     RoleViewer,
			resource: ResourceProject,
			action:   ActionUpdate,
			expected: false,
		},

		// Invalid role
		{
			name:     "Invalid role has no permissions",
			role:     Role("invalid"),
			resource: ResourceProject,
			action:   ActionRead,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := HasPermission(tt.role, tt.resource, tt.action)
			if result != tt.expected {
				t.Errorf("HasPermission(%s, %s, %s) = %v, want %v", tt.role, tt.resource, tt.action, result, tt.expected)
			}
		})
	}
}

func TestHasAnyRole(t *testing.T) {
	tests := []struct {
		name         string
		userRoles    []Role
		allowedRoles []Role
		expected     bool
	}{
		{
			name:         "User has one of the allowed roles",
			userRoles:    []Role{RoleViewer},
			allowedRoles: []Role{RoleTenantAdmin, RoleViewer},
			expected:     true,
		},
		{
			name:         "User has none of the allowed roles",
			userRoles:    []Role{RoleViewer},
			allowedRoles: []Role{RoleTenantAdmin, RoleProjectAdmin},
			expected:     false,
		},
		{
			name:         "Empty user roles",
			userRoles:    []Role{},
			allowedRoles: []Role{RoleTenantAdmin},
			expected:     false,
		},
		{
			name:         "User has multiple roles including allowed",
			userRoles:    []Role{RoleViewer, RoleTestEngineer},
			allowedRoles: []Role{RoleTenantAdmin, RoleProjectAdmin},
			expected:     false,
		},
		{
			name:         "User has multiple roles one matches",
			userRoles:    []Role{RoleViewer, RoleTenantAdmin},
			allowedRoles: []Role{RoleTenantAdmin, RoleProjectAdmin},
			expected:     true,
		},
		{
			name:         "SuperAdmin in allowed roles",
			userRoles:    []Role{RoleSuperAdmin},
			allowedRoles: []Role{RoleSuperAdmin, RoleTenantAdmin, RoleProjectAdmin},
			expected:     true,
		},
		{
			name:         "SuperAdmin always allowed",
			userRoles:    []Role{RoleSuperAdmin},
			allowedRoles: []Role{RoleTenantAdmin, RoleProjectAdmin},
			expected:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := HasAnyRole(tt.userRoles, tt.allowedRoles...)
			if result != tt.expected {
				t.Errorf("HasAnyRole(%v, %v) = %v, want %v", tt.userRoles, tt.allowedRoles, result, tt.expected)
			}
		})
	}
}

func TestHasAllRoles(t *testing.T) {
	tests := []struct {
		name          string
		userRoles     []Role
		requiredRoles []Role
		expected      bool
	}{
		{
			name:          "User has all required roles",
			userRoles:     []Role{RoleViewer, RoleTestEngineer},
			requiredRoles: []Role{RoleViewer, RoleTestEngineer},
			expected:      true,
		},
		{
			name:          "User has some required roles",
			userRoles:     []Role{RoleViewer},
			requiredRoles: []Role{RoleViewer, RoleTestEngineer},
			expected:      false,
		},
		{
			name:          "User has extra roles",
			userRoles:     []Role{RoleViewer, RoleTestEngineer, RoleProjectAdmin},
			requiredRoles: []Role{RoleViewer, RoleTestEngineer},
			expected:      true,
		},
		{
			name:          "Empty user roles",
			userRoles:     []Role{},
			requiredRoles: []Role{RoleViewer},
			expected:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := HasAllRoles(tt.userRoles, tt.requiredRoles...)
			if result != tt.expected {
				t.Errorf("HasAllRoles(%v, %v) = %v, want %v", tt.userRoles, tt.requiredRoles, result, tt.expected)
			}
		})
	}
}

func TestHasPermissionFromContext(t *testing.T) {
	tests := []struct {
		name     string
		ctx      context.Context
		resource Resource
		action   Action
		expected bool
	}{
		{
			name:     "Context with SuperAdmin role has all permissions",
			ctx:      context.WithValue(context.Background(), RolesKey, []Role{RoleSuperAdmin}),
			resource: ResourceTenant,
			action:   ActionDelete,
			expected: true,
		},
		{
			name:     "Context with TenantAdmin has correct permissions",
			ctx:      context.WithValue(context.Background(), RolesKey, []Role{RoleTenantAdmin}),
			resource: ResourceUser,
			action:   ActionCreate,
			expected: true,
		},
		{
			name:     "Context with TenantAdmin lacks delete tenant permission",
			ctx:      context.WithValue(context.Background(), RolesKey, []Role{RoleTenantAdmin}),
			resource: ResourceTenant,
			action:   ActionDelete,
			expected: false,
		},
		{
			name:     "Context with multiple roles",
			ctx:      context.WithValue(context.Background(), RolesKey, []Role{RoleViewer, RoleTestEngineer}),
			resource: ResourceTestCase,
			action:   ActionCreate,
			expected: true,
		},
		{
			name:     "Empty context",
			ctx:      context.Background(),
			resource: ResourceProject,
			action:   ActionRead,
			expected: false,
		},
		{
			name:     "Context with empty roles",
			ctx:      context.WithValue(context.Background(), RolesKey, []Role{}),
			resource: ResourceProject,
			action:   ActionRead,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := HasPermissionFromContext(tt.ctx, tt.resource, tt.action)
			if result != tt.expected {
				t.Errorf("HasPermissionFromContext() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestParseRoles(t *testing.T) {
	tests := []struct {
		name          string
		rolesStr      string
		expectedRoles []Role
	}{
		{
			name:          "Single valid role",
			rolesStr:      "super_admin",
			expectedRoles: []Role{RoleSuperAdmin},
		},
		{
			name:          "Multiple valid roles",
			rolesStr:      "tenant_admin, project_admin",
			expectedRoles: []Role{RoleTenantAdmin, RoleProjectAdmin},
		},
		{
			name:          "Roles with spaces",
			rolesStr:      "  viewer , test_engineer  ",
			expectedRoles: []Role{RoleViewer, RoleTestEngineer},
		},
		{
			name:          "Invalid roles filtered out",
			rolesStr:      "super_admin, invalid_role, viewer",
			expectedRoles: []Role{RoleSuperAdmin, RoleViewer},
		},
		{
			name:          "Empty string",
			rolesStr:      "",
			expectedRoles: nil,
		},
		{
			name:          "Whitespace only",
			rolesStr:      "   ",
			expectedRoles: nil,
		},
		{
			name:          "All invalid roles",
			rolesStr:      "invalid1, invalid2",
			expectedRoles: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ParseRoles(tt.rolesStr)
			if len(result) != len(tt.expectedRoles) {
				t.Errorf("ParseRoles(%q) = %v, want %v", tt.rolesStr, result, tt.expectedRoles)
				return
			}
			for i, role := range result {
				if role != tt.expectedRoles[i] {
					t.Errorf("ParseRoles(%q)[%d] = %v, want %v", tt.rolesStr, i, role, tt.expectedRoles[i])
				}
			}
		})
	}
}

func TestGetAllowedActions(t *testing.T) {
	tests := []struct {
		name     string
		role     Role
		resource Resource
		expected []Action
	}{
		{
			name:     "TenantAdmin on User",
			role:     RoleTenantAdmin,
			resource: ResourceUser,
			expected: []Action{ActionCreate, ActionRead, ActionUpdate, ActionDelete},
		},
		{
			name:     "Viewer on Project",
			role:     RoleViewer,
			resource: ResourceProject,
			expected: []Action{ActionRead},
		},
		{
			name:     "TestEngineer on TestCase",
			role:     RoleTestEngineer,
			resource: ResourceTestCase,
			expected: []Action{ActionCreate, ActionRead, ActionUpdate},
		},
		{
			name:     "ProjectAdmin on Role",
			role:     RoleProjectAdmin,
			resource: ResourceRole,
			expected: nil,
		},
		{
			name:     "Invalid role",
			role:     Role("invalid"),
			resource: ResourceProject,
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetAllowedActions(tt.role, tt.resource)
			if len(result) != len(tt.expected) {
				t.Errorf("GetAllowedActions(%s, %s) = %v, want %v", tt.role, tt.resource, result, tt.expected)
				return
			}
			for i, action := range result {
				if action != tt.expected[i] {
					t.Errorf("GetAllowedActions(%s, %s)[%d] = %v, want %v", tt.role, tt.resource, i, action, tt.expected[i])
				}
			}
		})
	}
}

func TestRBACMiddlewareRequireRoles(t *testing.T) {
	tests := []struct {
		name           string
		userRoles      []Role
		requiredRoles  []Role
		expectedStatus int
	}{
		{
			name:           "User has required role",
			userRoles:      []Role{RoleTenantAdmin},
			requiredRoles:  []Role{RoleTenantAdmin},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "User does not have required role",
			userRoles:      []Role{RoleViewer},
			requiredRoles:  []Role{RoleTenantAdmin},
			expectedStatus: http.StatusForbidden,
		},
		{
			name:           "User has one of multiple required roles",
			userRoles:      []Role{RoleViewer},
			requiredRoles:  []Role{RoleTenantAdmin, RoleViewer},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "User has no roles",
			userRoles:      nil,
			requiredRoles:  []Role{RoleViewer},
			expectedStatus: http.StatusForbidden,
		},
		{
			name:           "SuperAdmin passes all role checks",
			userRoles:      []Role{RoleSuperAdmin},
			requiredRoles:  []Role{RoleTenantAdmin},
			expectedStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			middleware := RequireRoles(tt.requiredRoles...)

			handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))

			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			if tt.userRoles != nil {
				req = req.WithContext(context.WithValue(context.Background(), RolesKey, tt.userRoles))
			}

			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}

func TestRBACMiddlewareRequirePermission(t *testing.T) {
	tests := []struct {
		name           string
		userRoles      []Role
		resource       Resource
		action         Action
		expectedStatus int
	}{
		{
			name:           "User has permission",
			userRoles:      []Role{RoleTenantAdmin},
			resource:       ResourceUser,
			action:         ActionCreate,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "User lacks permission",
			userRoles:      []Role{RoleViewer},
			resource:       ResourceUser,
			action:         ActionCreate,
			expectedStatus: http.StatusForbidden,
		},
		{
			name:           "SuperAdmin has all permissions",
			userRoles:      []Role{RoleSuperAdmin},
			resource:       ResourceTenant,
			action:         ActionDelete,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "TestEngineer can create test cases",
			userRoles:      []Role{RoleTestEngineer},
			resource:       ResourceTestCase,
			action:         ActionCreate,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "TestEngineer cannot delete projects",
			userRoles:      []Role{RoleTestEngineer},
			resource:       ResourceProject,
			action:         ActionDelete,
			expectedStatus: http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			middleware := RequirePermission(tt.resource, tt.action)

			handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))

			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			req = req.WithContext(context.WithValue(context.Background(), RolesKey, tt.userRoles))

			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}
		})
	}
}

func TestRoleString(t *testing.T) {
	if RoleSuperAdmin.String() != "super_admin" {
		t.Errorf("RoleSuperAdmin.String() = %s, want super_admin", RoleSuperAdmin.String())
	}
	if RoleViewer.String() != "viewer" {
		t.Errorf("RoleViewer.String() = %s, want viewer", RoleViewer.String())
	}
}

func TestPermissionString(t *testing.T) {
	perm := Permission{Resource: ResourceProject, Action: ActionRead}
	expected := "project:read"
	if perm.String() != expected {
		t.Errorf("Permission.String() = %s, want %s", perm.String(), expected)
	}
}
