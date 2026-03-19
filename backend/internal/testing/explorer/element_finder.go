// Package explorer provides element finding functionality.
package explorer

import (
	"context"
	"fmt"

	"github.com/playwright-community/playwright-go"
)

// ElementFinder finds elements on a page using various strategies.
type ElementFinder struct {
	page playwright.Page
}

// NewElementFinder creates a new ElementFinder.
func NewElementFinder(page playwright.Page) *ElementFinder {
	return &ElementFinder{page: page}
}

// FindBySelector finds elements matching a CSS selector.
func (f *ElementFinder) FindBySelector(ctx context.Context, selector string) ([]FeaturePoint, error) {
	result, err := f.page.Evaluate(`
		(selector) => {
			const elements = document.querySelectorAll(selector);
			return Array.from(elements).map(el => {
				const path = [];
				let current = el;
				while (current && current !== document.body) {
					let s = current.tagName.toLowerCase();
					if (current.id) {
						s += '#' + current.id;
						path.unshift(s);
						break;
					} else if (current.className && typeof current.className === 'string') {
						const classes = current.className.split(' ').filter(c => c).join('.');
						if (classes) s += '.' + classes;
					}
					path.unshift(s);
					current = current.parentElement;
				}
				return {
					selector: path.join(' > '),
					tagName: el.tagName.toLowerCase(),
					id: el.id || '',
					classes: el.className ? el.className.toString().split(' ').filter(c => c) : [],
					text: el.textContent ? el.textContent.trim().substring(0, 100) : '',
					role: el.getAttribute('role') || '',
					inputType: el.tagName === 'INPUT' ? (el.type || 'text') : ''
				};
			});
		}
	`, selector)

	if err != nil {
		return nil, err
	}

	return f.convertToFeaturePoints(result), nil
}

// FindByRole finds elements with a specific ARIA role.
func (f *ElementFinder) FindByRole(ctx context.Context, role string) ([]FeaturePoint, error) {
	selector := fmt.Sprintf("[role='%s'], %s", role, role)
	return f.FindBySelector(ctx, selector)
}

// FindButtons finds all button elements.
func (f *ElementFinder) FindButtons(ctx context.Context) ([]FeaturePoint, error) {
	selectors := []string{
		"button",
		"[role='button']",
		"input[type='button']",
		"input[type='submit']",
		"a",
	}

	var allPoints []FeaturePoint
	for _, sel := range selectors {
		points, err := f.FindBySelector(ctx, sel)
		if err != nil {
			continue
		}
		allPoints = append(allPoints, points...)
	}

	return allPoints, nil
}

// FindInputs finds all input elements.
func (f *ElementFinder) FindInputs(ctx context.Context) ([]FeaturePoint, error) {
	selectors := []string{
		"input",
		"textarea",
		"select",
		"[contenteditable]",
	}

	var allPoints []FeaturePoint
	for _, sel := range selectors {
		points, err := f.FindBySelector(ctx, sel)
		if err != nil {
			continue
		}
		allPoints = append(allPoints, points...)
	}

	return allPoints, nil
}

// FindLinks finds all link elements.
func (f *ElementFinder) FindLinks(ctx context.Context) ([]FeaturePoint, error) {
	return f.FindBySelector(ctx, "a[href]")
}

// FindForms finds all form elements.
func (f *ElementFinder) FindForms(ctx context.Context) ([]FeaturePoint, error) {
	return f.FindBySelector(ctx, "form")
}

// FindByText finds elements containing specific text.
func (f *ElementFinder) FindByText(ctx context.Context, text string) ([]FeaturePoint, error) {
	xpath := fmt.Sprintf("//*[contains(text(), '%s')]", text)

	result, err := f.page.Evaluate(xpath, nil)
	if err != nil {
		return nil, err
	}

	return f.convertToFeaturePoints(result), nil
}

// FindInteractive finds all interactive elements.
func (f *ElementFinder) FindInteractive(ctx context.Context) ([]FeaturePoint, error) {
	selector := `
		button, [role='button'], 
		a[href], 
		input:not([type='hidden']), 
		select, textarea,
		[onclick], [onchange], [onfocus],
		[tabindex],
		[contenteditable]
	`
	return f.FindBySelector(ctx, selector)
}

// FindByLabel finds form elements associated with a label.
func (f *ElementFinder) FindByLabel(ctx context.Context, labelText string) ([]FeaturePoint, error) {
	result, err := f.page.Evaluate(labelText, nil)
	if err != nil {
		return nil, err
	}

	return f.convertToFeaturePoints(result), nil
}

// convertToFeaturePoints converts evaluate results to FeaturePoints.
func (f *ElementFinder) convertToFeaturePoints(result interface{}) []FeaturePoint {
	if result == nil {
		return nil
	}

	// Handle different result types
	var items []interface{}
	switch v := result.(type) {
	case []interface{}:
		items = v
	case map[string]interface{}:
		// Single element
		items = []interface{}{v}
	default:
		return nil
	}

	var points []FeaturePoint
	for _, item := range items {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}

		fp := FeaturePoint{
			TagName: getString(m, "tagName"),
			ID:      getString(m, "id"),
			Text:    getString(m, "text"),
			Role:    getString(m, "role"),
		}

		if sel, ok := m["selector"].(string); ok {
			fp.Path = sel
		}

		if classes, ok := m["classes"].([]interface{}); ok {
			fp.Classes = make([]string, len(classes))
			for i, c := range classes {
				if s, ok := c.(string); ok {
					fp.Classes[i] = s
				}
			}
		}

		if inputType, ok := m["inputType"].(string); ok {
			fp.InputType = inputType
		}

		points = append(points, fp)
	}

	return points
}

func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}
