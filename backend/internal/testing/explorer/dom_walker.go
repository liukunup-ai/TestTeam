// Package explorer provides DOM walking functionality using BFS algorithm.
package explorer

import (
	"context"
	"fmt"

	"github.com/playwright-community/playwright-go"
)

// DOMWalker performs BFS traversal of the DOM tree.
type DOMWalker struct {
	page     playwright.Page
	maxDepth int
}

// DOMWalkerOption is a functional option for DOMWalker.
type DOMWalkerOption func(*DOMWalker)

// WithMaxDepth sets the maximum depth for traversal.
func WithMaxDepthForWalker(depth int) DOMWalkerOption {
	return func(w *DOMWalker) {
		w.maxDepth = depth
	}
}
func WithMaxDepth(depth int) DOMWalkerOption {
	return func(w *DOMWalker) {
		w.maxDepth = depth
	}
}

// NewDOMWalker creates a new DOMWalker instance.
func NewDOMWalker(page playwright.Page, opts ...DOMWalkerOption) *DOMWalker {
	w := &DOMWalker{
		page:     page,
		maxDepth: 20,
	}

	for _, opt := range opts {
		opt(w)
	}

	return w
}

// Walk performs BFS traversal of the DOM and returns all feature points.
func (w *DOMWalker) Walk(ctx context.Context) ([]FeaturePoint, error) {
	if w.page == nil {
		return nil, fmt.Errorf("page is nil")
	}

	var points []FeaturePoint
	queue := []domNode{{
		selector: "html",
		depth:    0,
	}}

	for len(queue) > 0 {
		select {
		case <-ctx.Done():
			return points, ctx.Err()
		default:
		}

		// Get next node from queue (BFS)
		node := queue[0]
		queue = queue[1:]

		// Skip if exceeding max depth
		if node.depth > w.maxDepth {
			continue
		}

		// Get element info
		info, err := w.getElementInfo(ctx, node.selector)
		if err != nil {
			// Element might have been removed, skip it
			continue
		}

		// Only record elements with meaningful content or interactivity
		if w.isRelevantElement(info) {
			points = append(points, FeaturePoint{
				Path:          node.selector,
				TagName:       info.tagName,
				ID:            info.id,
				Classes:       info.classes,
				Text:          info.text,
				Attributes:    info.attributes,
				Role:          info.role,
				InputType:     info.inputType,
				IsInteractive: info.isInteractive,
				ChildrenCount: info.childrenCount,
				Depth:         node.depth,
			})
		}

		// Get children and add to queue
		children, err := w.getChildrenSelectors(ctx, node.selector)
		if err != nil {
			continue
		}

		nextDepth := node.depth + 1
		for _, childSelector := range children {
			queue = append(queue, domNode{
				selector: childSelector,
				depth:    nextDepth,
			})
		}
	}

	return points, nil
}

// domNode represents a node in the traversal queue.
type domNode struct {
	selector string
	depth    int
}

// elementInfo holds extracted element information.
type elementInfo struct {
	tagName       string
	id            string
	classes       []string
	text          string
	attributes    map[string]string
	role          string
	inputType     string
	isInteractive bool
	childrenCount int
}

// getElementInfo extracts information about an element.
func (w *DOMWalker) getElementInfo(ctx context.Context, selector string) (*elementInfo, error) {
	// Get tag name
	tagName, err := w.page.Evaluate(fmt.Sprintf(`
		() => {
			const el = document.querySelector('%s');
			return el ? el.tagName.toLowerCase() : null;
		}
	`, selector), nil)
	if err != nil || tagName == nil {
		return nil, fmt.Errorf("failed to get tag name")
	}

	// Get ID
	id, _ := w.page.Evaluate(fmt.Sprintf(`
		() => {
			const el = document.querySelector('%s');
			return el ? el.id : '';
		}
	`, selector), nil)

	// Get classes
	classes, _ := w.page.Evaluate(fmt.Sprintf(`
		() => {
			const el = document.querySelector('%s');
			return el ? Array.from(el.classList) : [];
		}
	`, selector), nil)

	// Get text content
	text, _ := w.page.Evaluate(fmt.Sprintf(`
		() => {
			const el = document.querySelector('%s');
			if (!el) return '';
			// Get direct text content, trimmed
			let text = '';
			el.childNodes.forEach(node => {
				if (node.nodeType === Node.TEXT_NODE) {
					text += node.textContent;
				}
			});
			return text.trim().substring(0, 100); // Limit text length
		}
	`, selector), nil)

	// Get role
	role, _ := w.page.Evaluate(fmt.Sprintf(`
		() => {
			const el = document.querySelector('%s');
			return el ? (el.getAttribute('role') || '') : '';
		}
	`, selector), nil)

	// Get input type if it's an input element
	inputType, _ := w.page.Evaluate(fmt.Sprintf(`
		() => {
			const el = document.querySelector('%s');
			if (!el || el.tagName.toLowerCase() !== 'input') return '';
			return el.type || 'text';
		}
	`, selector), nil)

	// Get children count
	childrenCount, _ := w.page.Evaluate(fmt.Sprintf(`
		() => {
			const el = document.querySelector('%s');
			return el ? el.children.length : 0;
		}
	`, selector), nil)

	// Check if interactive
	isInteractive, _ := w.page.Evaluate(fmt.Sprintf(`
		() => {
			const el = document.querySelector('%s');
			if (!el) return false;
			const tag = el.tagName.toLowerCase();
			const role = el.getAttribute('role') || '';
			// Check for interactive elements
			if (['a', 'button', 'input', 'select', 'textarea', 'details'].includes(tag)) return true;
			if (['button', 'link', 'menuitem', 'checkbox', 'radio', 'textbox'].includes(role)) return true;
			// Check for onclick or interactive handlers
			if (el.onclick || el.onchange || el.onfocus) return true;
			// Check for tabindex (make focusable)
			if (el.getAttribute('tabindex') !== null) return true;
			return false;
		}
	`, selector), nil)

	// Get data attributes
	dataAttrs, _ := w.page.Evaluate(fmt.Sprintf(`
		() => {
			const el = document.querySelector('%s');
			if (!el) return {};
			const attrs = {};
			for (const attr of el.attributes) {
				if (attr.name.startsWith('data-')) {
					attrs[attr.name] = attr.value;
				}
			}
			return attrs;
		}
	`, selector), nil)

	info := &elementInfo{
		tagName:       tagName.(string),
		id:            getStringOrDefault(id, ""),
		classes:       extractStringArray(classes),
		text:          getStringOrDefault(text, ""),
		role:          getStringOrDefault(role, ""),
		inputType:     getStringOrDefault(inputType, ""),
		childrenCount: extractInt(childrenCount),
		isInteractive: isInteractive == true,
		attributes:    extractMap(dataAttrs),
	}

	return info, nil
}

// getChildrenSelectors returns CSS selectors for all children of an element.
func (w *DOMWalker) getChildrenSelectors(ctx context.Context, parentSelector string) ([]string, error) {
	result, err := w.page.Evaluate(fmt.Sprintf(`
		() => {
			const parent = document.querySelector('%s');
			if (!parent || !parent.children.length) return [];
			return Array.from(parent.children).map((child, idx) => {
				// Use nth-child for stable selection
				return '%s > :nth-child(' + (idx + 1) + ')';
			});
		}
	`, parentSelector, parentSelector), nil)
	if err != nil {
		return nil, err
	}

	return extractStringArray(result), nil
}

// isRelevantElement determines if an element should be recorded.
func (w *DOMWalker) isRelevantElement(info *elementInfo) bool {
	// Skip invisible elements
	if info.tagName == "script" || info.tagName == "style" || info.tagName == "meta" ||
		info.tagName == "link" || info.tagName == "noscript" || info.tagName == "template" {
		return false
	}

	// Skip empty non-interactive containers
	if !info.isInteractive && info.childrenCount > 0 && info.text == "" && info.id == "" {
		return false
	}

	return true
}

// Helper functions

func getStringOrDefault(v interface{}, def string) string {
	if v == nil {
		return def
	}
	if s, ok := v.(string); ok {
		return s
	}
	return def
}

func extractStringArray(v interface{}) []string {
	if v == nil {
		return nil
	}
	if arr, ok := v.([]interface{}); ok {
		result := make([]string, 0, len(arr))
		for _, item := range arr {
			if s, ok := item.(string); ok {
				result = append(result, s)
			}
		}
		return result
	}
	return nil
}

func extractInt(v interface{}) int {
	if v == nil {
		return 0
	}
	if f, ok := v.(float64); ok {
		return int(f)
	}
	return 0
}

func extractMap(v interface{}) map[string]string {
	if v == nil {
		return nil
	}
	if m, ok := v.(map[string]interface{}); ok {
		result := make(map[string]string)
		for k, val := range m {
			if s, ok := val.(string); ok {
				result[k] = s
			}
		}
		return result
	}
	return nil
}
