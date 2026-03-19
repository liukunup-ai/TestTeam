// Package analyzer provides requirement analysis functionality for test generation.
package analyzer

import (
	"strings"
)

// TestType represents the type of test to be generated.
type TestType string

const (
	// TestTypeFunctional represents functional testing.
	TestTypeFunctional TestType = "functional"
	// TestTypePerformance represents performance testing.
	TestTypePerformance TestType = "performance"
	// TestTypeSecurity represents security testing.
	TestTypeSecurity TestType = "security"
	// TestTypeIntegration represents integration testing.
	TestTypeIntegration TestType = "integration"
	// TestTypeUnit represents unit testing.
	TestTypeUnit TestType = "unit"
	// TestTypeE2E represents end-to-end testing.
	TestTypeE2E TestType = "e2e"
)

// TestTarget represents a target to be tested.
type TestTarget struct {
	Name        string   `json:"name"`              // Target name (e.g., "API endpoint", "Database")
	Type        string   `json:"type"`              // Target type (e.g., "function", "endpoint", "module")
	Description string   `json:"description"`       // Description of what to test
	Methods     []string `json:"methods,omitempty"` // Methods or operations to test
}

// Constraint represents a constraint or requirement condition.
type Constraint struct {
	Type        string `json:"type"`        // Constraint type (e.g., "time", "resource", "permission")
	Value       string `json:"value"`       // Constraint value
	Description string `json:"description"` // Description of the constraint
}

// Risk represents a potential risk identified in the requirements.
type Risk struct {
	Description string `json:"description"` // Risk description
	Severity    string `json:"severity"`    // Severity level: low, medium, high
	Category    string `json:"category"`    // Risk category (e.g., "data", "performance", "security")
}

// Requirement represents a parsed user requirement.
type Requirement struct {
	OriginalText string       `json:"original_text"` // Original requirement text
	Summary      string       `json:"summary"`       // Brief summary of the requirement
	Targets      []TestTarget `json:"targets"`       // Test targets identified
	TestTypes    []TestType   `json:"test_types"`    // Identified test types
	Constraints  []Constraint `json:"constraints"`   // Identified constraints
	Risks        []Risk       `json:"risks"`         // Identified risks
}

// AnalysisResult contains the results of requirement analysis.
type AnalysisResult struct {
	Requirements []Requirement `json:"requirements"`    // Parsed requirements
	PrimaryType  TestType      `json:"primary_type"`    // Primary test type
	Summary      string        `json:"summary"`         // Summary of the analysis
	Error        string        `json:"error,omitempty"` // Error message if analysis failed
}

// DetectTestTypes identifies test types from requirement text.
func DetectTestTypes(text string) []TestType {
	text = strings.ToLower(text)
	types := make([]TestType, 0)
	seen := make(map[TestType]bool)

	// Security keywords
	securityKeywords := []string{"security", "auth", "authentication", "authorization", "permission", "vulnerability", "attack", "injection", "xss", "csrf", "encrypt", "password", "token", "jwt", "oauth"}
	for _, kw := range securityKeywords {
		if strings.Contains(text, kw) && !seen[TestTypeSecurity] {
			types = append(types, TestTypeSecurity)
			seen[TestTypeSecurity] = true
			break
		}
	}

	// Performance keywords
	perfKeywords := []string{"performance", "latency", "throughput", "load", "stress", "benchmark", "speed", "response time", "concurrent", "rps", "qps"}
	for _, kw := range perfKeywords {
		if strings.Contains(text, kw) && !seen[TestTypePerformance] {
			types = append(types, TestTypePerformance)
			seen[TestTypePerformance] = true
			break
		}
	}

	// Integration keywords
	integrationKeywords := []string{"integration", "integrate", "api", "endpoint", "service", "microservice", "database", "external"}
	for _, kw := range integrationKeywords {
		if strings.Contains(text, kw) && !seen[TestTypeIntegration] {
			types = append(types, TestTypeIntegration)
			seen[TestTypeIntegration] = true
			break
		}
	}

	// E2E keywords
	e2eKeywords := []string{"end-to-end", "e2e", "user flow", "ui", "interface", "browser", "click", "navigate"}
	for _, kw := range e2eKeywords {
		if strings.Contains(text, kw) && !seen[TestTypeE2E] {
			types = append(types, TestTypeE2E)
			seen[TestTypeE2E] = true
			break
		}
	}

	// Default to functional if no specific type found
	if len(types) == 0 {
		types = append(types, TestTypeFunctional)
	}

	return types
}
