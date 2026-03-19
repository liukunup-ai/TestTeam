// Package explorer provides web page traversal and element discovery functionality.
// It uses Playwright to navigate web pages and collect feature points using BFS algorithm.
package explorer

import (
	"context"
	"fmt"
	"sync"

	"github.com/playwright-community/playwright-go"
)

// FeaturePoint represents a discovered feature point on a web page.
type FeaturePoint struct {
	// Path is the DOM path from root to this element (e.g., "body > div:nth-child(2) > button")
	Path string

	// TagName is the HTML tag name of the element
	TagName string

	// ID is the element's ID attribute if present
	ID string

	// Classes is the list of CSS classes on the element
	Classes []string

	// Text is the text content of the element (if readable)
	Text string

	// Attributes is a map of other relevant attributes
	Attributes map[string]string

	// Role is the accessibility role if available
	Role string

	// InputType is the type if this is an input element
	InputType string

	// IsInteractive indicates if the element is likely interactive
	IsInteractive bool

	// ChildrenCount is the number of child elements
	ChildrenCount int

	// Depth is the depth in the DOM tree (root = 0)
	Depth int
}

// Explorer manages the web page exploration process.
type Explorer struct {
	mu            sync.RWMutex
	page          playwright.Page
	browser       playwright.Browser
	browserCtx    playwright.BrowserContext
	featurePoints []FeaturePoint
	maxDepth      int
}

// ExplorerOption is a functional option for Explorer.
type ExplorerOption func(*Explorer)

// WithMaxDepth sets the maximum depth for DOM traversal.
func WithExplorerMaxDepth(depth int) ExplorerOption {
	return func(e *Explorer) {
		e.maxDepth = depth
	}
}


// NewExplorer creates a new Explorer instance.
func NewExplorer(opts ...ExplorerOption) (*Explorer, error) {
	e := &Explorer{
		maxDepth: 20, // default max depth
	}

	for _, opt := range opts {
		opt(e)
	}

	return e, nil
}

// Start launches a browser and creates a new page.
func (e *Explorer) Start(ctx context.Context) error {
	pw, err := playwright.Run()
	if err != nil {
		return fmt.Errorf("failed to start playwright: %w", err)
	}

	browser, err := pw.Chromium.Launch()
	if err != nil {
		pw.Stop()
		return fmt.Errorf("failed to launch browser: %w", err)
	}

	browserCtx, err := browser.NewContext()
	if err != nil {
		browser.Close()
		pw.Stop()
		return fmt.Errorf("failed to create browser context: %w", err)
	}

	page, err := browserCtx.NewPage()
	if err != nil {
		browserCtx.Close()
		browser.Close()
		pw.Stop()
		return fmt.Errorf("failed to create page: %w", err)
	}

	e.page = page
	e.browser = browser
	e.browserCtx = browserCtx
	e.featurePoints = nil

	return nil
}

// Navigate opens a URL.
func (e *Explorer) Navigate(ctx context.Context, url string) error {
	if e.page == nil {
		return fmt.Errorf("explorer not started, call Start first")
	}

	_, err := e.page.Goto(url)
	return err
}

// Walk performs BFS traversal of the DOM and collects feature points.
func (e *Explorer) Walk(ctx context.Context) error {
	if e.page == nil {
		return fmt.Errorf("explorer not started, call Start first")
	}

	walker := NewDOMWalker(e.page, WithMaxDepth(e.maxDepth))
	points, err := walker.Walk(ctx)
	if err != nil {
		return fmt.Errorf("DOM walk failed: %w", err)
	}

	e.mu.Lock()
	e.featurePoints = points
	e.mu.Unlock()

	return nil
}

// GetFeaturePoints returns all discovered feature points.
func (e *Explorer) GetFeaturePoints() []FeaturePoint {
	e.mu.RLock()
	defer e.mu.RUnlock()

	result := make([]FeaturePoint, len(e.featurePoints))
	copy(result, e.featurePoints)
	return result
}

// FindElements finds elements matching the given criteria.
func (e *Explorer) FindElements(ctx context.Context, selector string) ([]FeaturePoint, error) {
	if e.page == nil {
		return nil, fmt.Errorf("explorer not started, call Start first")
	}

	walker := NewDOMWalker(e.page)
	return walker.Walk(ctx)
}


// Close closes the browser and releases resources.
func (e *Explorer) Close() error {
	if e.browserCtx != nil {
		e.browserCtx.Close()
	}
	if e.browser != nil {
		e.browser.Close()
	}
	e.page = nil
	e.browser = nil
	e.browserCtx = nil
	return nil
}
