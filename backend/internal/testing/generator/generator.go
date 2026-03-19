// Package generator provides test case generation functionality.
package generator

import (
	"fmt"
)

// Generator generates test cases from features using templates.
type Generator struct {
	storage *TestCaseStorage
}

// NewGenerator creates a new Generator instance.
func NewGenerator() *Generator {
	return &Generator{
		storage: NewTestCaseStorage(),
	}
}

// Generate generates a test case for a feature using the specified template.
func (g *Generator) Generate(req *GenerateRequest) (*GenerateResponse, error) {
	if req.Feature == nil {
		return nil, fmt.Errorf("feature is required")
	}

	// Get template - default to "basic" if not specified
	templateName := req.Generator
	if templateName == "" {
		templateName = "basic"
	}

	template, ok := Templates[templateName]
	if !ok {
		return nil, fmt.Errorf("template %s not found", templateName)
	}

	// Generate test case from template
	testCase := template.Apply(req.Feature, "")

	// Save to storage
	if err := g.storage.Save(testCase); err != nil {
		return nil, fmt.Errorf("failed to save test case: %w", err)
	}

	return &GenerateResponse{
		TestCase:  testCase,
		Template:  templateName,
		Generated: true,
	}, nil
}

// GenerateMultiple generates multiple test cases for a feature using different templates.
func (g *Generator) GenerateMultiple(feature *Feature, templateNames []string) ([]*GenerateResponse, error) {
	if feature == nil {
		return nil, fmt.Errorf("feature is required")
	}

	// If no templates specified, use all available templates
	if len(templateNames) == 0 {
		templateNames = ListTemplates()
	}

	var responses []*GenerateResponse
	for _, templateName := range templateNames {
		req := &GenerateRequest{
			Feature:   feature,
			Generator: templateName,
		}

		resp, err := g.Generate(req)
		if err != nil {
			// Continue with other templates even if one fails
			responses = append(responses, &GenerateResponse{
				TestCase:  nil,
				Template:  templateName,
				Generated: false,
			})
			continue
		}

		responses = append(responses, resp)
	}

	return responses, nil
}

// GetStorage returns the underlying test case storage.
func (g *Generator) GetStorage() *TestCaseStorage {
	return g.storage
}

// GenerateFromFeature generates test cases based on feature description.
// This is a convenience method that auto-selects appropriate templates.
func (g *Generator) GenerateFromFeature(feature *Feature) ([]*GenerateResponse, error) {
	if feature == nil {
		return nil, fmt.Errorf("feature is required")
	}

	// Auto-select templates based on priority
	templates := g.selectTemplatesForFeature(feature)
	return g.GenerateMultiple(feature, templates)
}

// selectTemplatesForFeature selects appropriate templates based on feature characteristics.
func (g *Generator) selectTemplatesForFeature(feature *Feature) []string {
	templates := []string{"basic", "happy_path"}

	// Add templates based on priority
	switch feature.Priority {
	case "high":
		templates = append(templates, "data_validation", "security")
	case "medium":
		templates = append(templates, "error_handling", "performance")
	case "low":
		templates = append(templates, "edge_case", "ui_interaction")
	}

	return templates
}

// GenerateWithAction generates a test case with a specific action.
func (g *Generator) GenerateWithAction(feature *Feature, templateName, action string) (*GenerateResponse, error) {
	if feature == nil {
		return nil, fmt.Errorf("feature is required")
	}

	template, ok := Templates[templateName]
	if !ok {
		return nil, fmt.Errorf("template %s not found", templateName)
	}

	// Generate test case with custom action
	testCase := template.Apply(feature, action)

	// Save to storage
	if err := g.storage.Save(testCase); err != nil {
		return nil, fmt.Errorf("failed to save test case: %w", err)
	}

	return &GenerateResponse{
		TestCase:  testCase,
		Template:  templateName,
		Generated: true,
	}, nil
}
