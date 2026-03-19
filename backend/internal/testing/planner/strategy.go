// Package planner provides test planning, strategy, and coverage analysis.
package planner

import (
	"fmt"
	"time"
)

// TestType represents the type of test
type TestType string

const (
	TestTypeUnit        TestType = "unit"
	TestTypeIntegration TestType = "integration"
	TestTypeE2E         TestType = "e2e"
	TestTypePerformance TestType = "performance"
	TestTypeSecurity    TestType = "security"
	TestTypeContract    TestType = "contract"
)

// Priority represents test priority levels
type Priority int

const (
	PriorityCritical Priority = iota
	PriorityHigh
	PriorityMedium
	PriorityLow
)

// Feature represents a feature to be tested
type Feature struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Module      string   `json:"module"`
	Tags        []string `json:"tags,omitempty"`
}

// TestCase represents a single test case
type TestCase struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	TestType      TestType `json:"test_type"`
	Priority      Priority `json:"priority"`
	FeatureID     string   `json:"feature_id"`
	Tags          []string `json:"tags,omitempty"`
	Preconditions []string `json:"preconditions,omitempty"`
	Steps         []string `json:"steps,omitempty"`
	Expected      string   `json:"expected"`
}

// TestStrategy defines the testing strategy for a module or feature
type TestStrategy struct {
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Module      string     `json:"module"`
	TestTypes   []TestType `json:"test_types"`
	Priorities  []Priority `json:"priorities"`
	Coverage    float64    `json:"coverage"` // Target coverage percentage
	Tags        []string   `json:"tags,omitempty"`
}

// StrategyOption is a functional option for configuring TestStrategy
type StrategyOption func(*TestStrategy)

// WithTestTypes sets the test types for the strategy
func WithTestTypes(types ...TestType) StrategyOption {
	return func(s *TestStrategy) {
		s.TestTypes = types
	}
}

// WithPriorities sets the priorities for the strategy
func WithPriorities(priorities ...Priority) StrategyOption {
	return func(s *TestStrategy) {
		s.Priorities = priorities
	}
}

// WithCoverage sets the target coverage for the strategy
func WithCoverage(coverage float64) StrategyOption {
	return func(s *TestStrategy) {
		s.Coverage = coverage
	}
}

// WithTags sets the tags for the strategy
func WithTags(tags ...string) StrategyOption {
	return func(s *TestStrategy) {
		s.Tags = tags
	}
}

// NewTestStrategy creates a new TestStrategy with options
func NewTestStrategy(name, description, module string, opts ...StrategyOption) *TestStrategy {
	s := &TestStrategy{
		Name:        name,
		Description: description,
		Module:      module,
		TestTypes:   []TestType{TestTypeUnit},
		Priorities:  []Priority{PriorityHigh, PriorityMedium, PriorityLow},
		Coverage:    80.0,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// TestPlan represents a complete test plan
type TestPlan struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Module      string        `json:"module"`
	Features    []Feature     `json:"features"`
	TestCases   []TestCase    `json:"test_cases"`
	Strategy    *TestStrategy `json:"strategy"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

// AddFeature adds a feature to the test plan
func (p *TestPlan) AddFeature(f Feature) {
	p.Features = append(p.Features, f)
}

// AddTestCase adds a test case to the test plan
func (p *TestPlan) AddTestCase(tc TestCase) {
	p.TestCases = append(p.TestCases, tc)
}

// GetTestCasesByType returns test cases filtered by test type
func (p *TestPlan) GetTestCasesByType(t TestType) []TestCase {
	var result []TestCase
	for _, tc := range p.TestCases {
		if tc.TestType == t {
			result = append(result, tc)
		}
	}
	return result
}

// GetTestCasesByPriority returns test cases filtered by priority
func (p *TestPlan) GetTestCasesByPriority(priority Priority) []TestCase {
	var result []TestCase
	for _, tc := range p.TestCases {
		if tc.Priority == priority {
			result = append(result, tc)
		}
	}
	return result
}

// String returns string representation of Priority
func (p Priority) String() string {
	switch p {
	case PriorityCritical:
		return "critical"
	case PriorityHigh:
		return "high"
	case PriorityMedium:
		return "medium"
	case PriorityLow:
		return "low"
	default:
		return fmt.Sprintf("unknown(%d)", p)
	}
}

// String returns string representation of TestType
func (t TestType) String() string {
	return string(t)
}
