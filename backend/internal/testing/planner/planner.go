// Package planner provides test planning, strategy, and coverage analysis.
package planner

import (
	"fmt"
	"time"
)

// AnalyzerResult represents the result of feature analysis
type AnalyzerResult struct {
	Features     []Feature           `json:"features"`
	Dependencies map[string][]string `json:"dependencies"`
	Complexity   map[string]int      `json:"complexity"`
	Risks        []string            `json:"risks"`
}

// PlannerOption is a functional option for configuring Planner
type PlannerOption func(*Planner)

// WithStrategy sets the test strategy for the planner
func WithStrategy(strategy *TestStrategy) PlannerOption {
	return func(p *Planner) {
		p.Strategy = strategy
	}
}

// WithCoverageTarget sets the coverage target for the planner
func WithCoverageTarget(target float64) PlannerOption {
	return func(p *Planner) {
		p.CoverageTarget = target
	}
}

// Planner is the main test planner
type Planner struct {
	Name           string
	Strategy       *TestStrategy
	CoverageTarget float64
	analyzer       *CoverageAnalyzer
}

// NewPlanner creates a new Planner
func NewPlanner(name string, opts ...PlannerOption) *Planner {
	p := &Planner{
		Name:           name,
		CoverageTarget: 80.0,
		analyzer:       NewCoverageAnalyzer(),
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

// AnalyzeFeatures analyzes features and returns analysis results
func (p *Planner) AnalyzeFeatures(features []Feature) *AnalyzerResult {
	result := &AnalyzerResult{
		Features:     features,
		Dependencies: make(map[string][]string),
		Complexity:   make(map[string]int),
		Risks:        []string{},
	}

	for _, f := range features {
		// Calculate complexity based on description length and tags
		complexity := len(f.Description) / 50
		if len(f.Tags) > 3 {
			complexity += len(f.Tags) - 3
		}
		result.Complexity[f.ID] = complexity

		// Identify potential risks
		if complexity > 10 {
			result.Risks = append(result.Risks,
				fmt.Sprintf("Feature %s has high complexity (%d)", f.Name, complexity))
		}
	}

	return result
}

// GenerateTestCases generates test cases based on features and strategy
func (p *Planner) GenerateTestCases(features []Feature) []TestCase {
	var testCases []TestCase

	for i, f := range features {
		// Generate unit tests
		testCases = append(testCases, TestCase{
			ID:          fmt.Sprintf("%s-ut-%d", f.ID, i*3+1),
			Name:        fmt.Sprintf("Unit test for %s", f.Name),
			Description: fmt.Sprintf("Unit tests for feature: %s", f.Name),
			TestType:    TestTypeUnit,
			Priority:    PriorityHigh,
			FeatureID:   f.ID,
			Tags:        f.Tags,
			Expected:    "All unit assertions pass",
		})

		// Generate integration tests
		testCases = append(testCases, TestCase{
			ID:          fmt.Sprintf("%s-it-%d", f.ID, i*3+2),
			Name:        fmt.Sprintf("Integration test for %s", f.Name),
			Description: fmt.Sprintf("Integration tests for feature: %s", f.Name),
			TestType:    TestTypeIntegration,
			Priority:    PriorityMedium,
			FeatureID:   f.ID,
			Tags:        f.Tags,
			Expected:    "Integration assertions pass",
		})

		// Generate E2E tests for complex features
		if len(f.Description) > 100 {
			testCases = append(testCases, TestCase{
				ID:          fmt.Sprintf("%s-e2e-%d", f.ID, i*3+3),
				Name:        fmt.Sprintf("E2E test for %s", f.Name),
				Description: fmt.Sprintf("End-to-end tests for feature: %s", f.Name),
				TestType:    TestTypeE2E,
				Priority:    PriorityMedium,
				FeatureID:   f.ID,
				Tags:        f.Tags,
				Expected:    "E2E flow completes successfully",
			})
		}
	}

	return testCases
}

// CreateTestPlan creates a test plan from features
func (p *Planner) CreateTestPlan(name, description, module string, features []Feature) *TestPlan {
	analysis := p.AnalyzeFeatures(features)
	testCases := p.GenerateTestCases(features)

	plan := &TestPlan{
		ID:          fmt.Sprintf("plan-%d", time.Now().Unix()),
		Name:        name,
		Description: description,
		Module:      module,
		Features:    analysis.Features,
		TestCases:   testCases,
		Strategy:    p.Strategy,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	return plan
}

// AnalyzeCoverage analyzes coverage for a test plan
func (p *Planner) AnalyzeCoverage(plan *TestPlan) *CoverageReport {
	items := []CoverageItem{}

	// Calculate line coverage based on test cases
	totalLines := len(plan.TestCases) * 10 // Simplified: 10 lines per test case
	coveredLines := 0
	for _, tc := range plan.TestCases {
		switch tc.TestType {
		case TestTypeUnit:
			coveredLines += 8
		case TestTypeIntegration:
			coveredLines += 6
		case TestTypeE2E:
			coveredLines += 4
		}
	}

	items = append(items, p.analyzer.AddCoverageItem(
		"line-coverage", CoverageLine, totalLines, coveredLines))

	// Calculate function coverage
	functions := len(plan.Features) * 5
	coveredFunctions := len(plan.TestCases)
	items = append(items, p.analyzer.AddCoverageItem(
		"function-coverage", CoverageFunction, functions, coveredFunctions))

	// Calculate branch coverage
	branches := len(plan.TestCases) * 4
	coveredBranches := len(plan.TestCases) * 2
	items = append(items, p.analyzer.AddCoverageItem(
		"branch-coverage", CoverageBranch, branches, coveredBranches))

	report := p.analyzer.AnalyzeCoverage(items)
	report.Module = plan.Module
	report.Timestamp = time.Now().Unix()

	return report
}

// ValidatePlan validates a test plan
func (p *Planner) ValidatePlan(plan *TestPlan) ([]string, bool) {
	var errors []string

	if plan.Name == "" {
		errors = append(errors, "test plan name is required")
	}
	if plan.Module == "" {
		errors = append(errors, "test plan module is required")
	}
	if len(plan.TestCases) == 0 {
		errors = append(errors, "test plan must have at least one test case")
	}

	// Validate test cases have required fields
	for _, tc := range plan.TestCases {
		if tc.Name == "" {
			errors = append(errors, fmt.Sprintf("test case %s has no name", tc.ID))
		}
		if tc.FeatureID == "" {
			errors = append(errors, fmt.Sprintf("test case %s has no feature reference", tc.ID))
		}
	}

	return errors, len(errors) == 0
}

// RecommendStrategy recommends a test strategy based on module type
func (p *Planner) RecommendStrategy(module string) *TestStrategy {
	strategies := map[string]*TestStrategy{
		"agent": NewTestStrategy(
			"Agent Testing Strategy",
			"Comprehensive testing for agent components",
			module,
			WithTestTypes(TestTypeUnit, TestTypeIntegration, TestTypeE2E),
			WithPriorities(PriorityCritical, PriorityHigh, PriorityMedium),
			WithCoverage(85.0),
		),
		"gateway": NewTestStrategy(
			"Gateway Testing Strategy",
			"Testing for gateway and protocol components",
			module,
			WithTestTypes(TestTypeUnit, TestTypeIntegration, TestTypeContract),
			WithPriorities(PriorityCritical, PriorityHigh),
			WithCoverage(90.0),
		),
		"storage": NewTestStrategy(
			"Storage Testing Strategy",
			"Testing for storage and database components",
			module,
			WithTestTypes(TestTypeUnit, TestTypeIntegration),
			WithPriorities(PriorityCritical, PriorityHigh, PriorityMedium),
			WithCoverage(80.0),
		),
		"channel": NewTestStrategy(
			"Channel Testing Strategy",
			"Testing for channel and communication components",
			module,
			WithTestTypes(TestTypeUnit, TestTypeIntegration, TestTypeE2E),
			WithPriorities(PriorityCritical, PriorityHigh),
			WithCoverage(85.0),
		),
	}

	if strategy, ok := strategies[module]; ok {
		return strategy
	}

	// Default strategy
	return NewTestStrategy(
		"Default Testing Strategy",
		"Default testing strategy",
		module,
		WithTestTypes(TestTypeUnit, TestTypeIntegration),
		WithCoverage(80.0),
	)
}
