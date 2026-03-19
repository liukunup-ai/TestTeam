// Package generator provides test case generation functionality.
package generator

import "time"

// TestCase represents a test case entity.
type TestCase struct {
	ID             int64     `json:"id"`
	FeatureID      int64     `json:"feature_id"`
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	Preconditions  string    `json:"preconditions"`
	TestSteps      string    `json:"test_steps"`
	ExpectedResult string    `json:"expected_result"`
	Priority       string    `json:"priority"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Feature represents a feature/entity from the planning phase.
type Feature struct {
	ID          int64  `json:"id"`
	ProjectID   int64  `json:"project_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Priority    string `json:"priority"`
	Status      string `json:"status"`
}

// GenerateRequest represents a test case generation request.
type GenerateRequest struct {
	Feature   *Feature
	Generator string // template name to use
}

// GenerateResponse represents the response from test case generation.
type GenerateResponse struct {
	TestCase  *TestCase
	Template  string
	Generated bool
}
