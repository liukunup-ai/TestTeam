package executor

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/playwright-community/playwright-go"
)

type TestResult struct {
	ID         string                 `json:"id"`
	Name       string                 `json:"name"`
	Status     string                 `json:"status"`
	Duration   int64                  `json:"duration"`
	Error      string                 `json:"error,omitempty"`
	Screenshot string                 `json:"screenshot,omitempty"`
	Logs       []string               `json:"logs,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

type TestCase struct {
	ID       string                 `json:"id"`
	Name     string                 `json:"name"`
	URL      string                 `json:"url"`
	Actions  []TestAction           `json:"actions,omitempty"`
	Timeout  int                    `json:"timeout"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

type TestAction struct {
	Type     string `json:"type"`
	Selector string `json:"selector,omitempty"`
	Value    string `json:"value,omitempty"`
	Timeout  int    `json:"timeout,omitempty"`
	Script   string `json:"script,omitempty"`
}

type ExecutorConfig struct {
	Browser       string    `json:"browser"`
	Headless      bool      `json:"headless"`
	Viewport      *Viewport `json:"viewport,omitempty"`
	Screenshots   bool      `json:"screenshots"`
	ScreenshotDir string    `json:"screenshot_dir"`
	TraceDir      string    `json:"trace_dir"`
	Timeout       int       `json:"timeout"`
}

type Viewport struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

func DefaultExecutorConfig() *ExecutorConfig {
	return &ExecutorConfig{
		Browser:       "chromium",
		Headless:      true,
		Screenshots:   true,
		ScreenshotDir: "./screenshots",
		Timeout:       30000,
		Viewport: &Viewport{
			Width:  1280,
			Height: 720,
		},
	}
}

type WebExecutor struct {
	config     *ExecutorConfig
	playwright *playwright.Playwright
	browser    playwright.Browser
	context    playwright.BrowserContext
	page       playwright.Page
}

func NewWebExecutor(config *ExecutorConfig) (*WebExecutor, error) {
	if config == nil {
		config = DefaultExecutorConfig()
	}

	if config.Screenshots && config.ScreenshotDir != "" {
		if err := os.MkdirAll(config.ScreenshotDir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create screenshot directory: %w", err)
		}
	}

	return &WebExecutor{config: config}, nil
}

func (e *WebExecutor) Start(ctx context.Context) error {
	pw, err := playwright.Run()
	if err != nil {
		return fmt.Errorf("failed to start playwright: %w", err)
	}
	e.playwright = pw

	browser, err := e.launchBrowser()
	if err != nil {
		return err
	}
	e.browser = browser

	viewport := playwright.Size{Width: 1280, Height: 720}
	if e.config.Viewport != nil {
		viewport = playwright.Size{Width: e.config.Viewport.Width, Height: e.config.Viewport.Height}
	}

	context, err := browser.NewContext(playwright.BrowserNewContextOptions{Viewport: &viewport})
	if err != nil {
		return fmt.Errorf("failed to create browser context: %w", err)
	}
	e.context = context

	page, err := context.NewPage()
	if err != nil {
		return fmt.Errorf("failed to create page: %w", err)
	}
	e.page = page

	return nil
}

func (e *WebExecutor) launchBrowser() (playwright.Browser, error) {
	launchOptions := playwright.BrowserTypeLaunchOptions{Headless: playwright.Bool(e.config.Headless)}

	switch e.config.Browser {
	case "chromium":
		return e.playwright.Chromium.Launch(launchOptions)
	case "firefox":
		return e.playwright.Firefox.Launch(launchOptions)
	case "webkit":
		return e.playwright.WebKit.Launch(launchOptions)
	default:
		return e.playwright.Chromium.Launch(launchOptions)
	}
}

func (e *WebExecutor) ExecuteTest(ctx context.Context, testCase *TestCase) (*TestResult, error) {
	result := &TestResult{
		ID:       testCase.ID,
		Name:     testCase.Name,
		Status:   "passed",
		Metadata: testCase.Metadata,
	}

	startTime := time.Now()

	if e.page == nil {
		if err := e.Start(ctx); err != nil {
			result.Status = "failed"
			result.Error = err.Error()
			return result, err
		}
	}

	for _, action := range testCase.Actions {
		if err := e.executeAction(ctx, action); err != nil {
			result.Status = "failed"
			result.Error = err.Error()
			break
		}
	}

	result.Duration = time.Since(startTime).Milliseconds()
	return result, nil
}

func (e *WebExecutor) executeAction(ctx context.Context, action TestAction) error {
	timeout := action.Timeout
	if timeout == 0 {
		timeout = e.config.Timeout
	}
	timeoutOpt := float64(timeout)

	switch action.Type {
	case "navigate":
		_, err := e.page.Goto(action.Value, playwright.PageGotoOptions{Timeout: &timeoutOpt})
		return err

	case "click":
		return e.page.Click(action.Selector, playwright.PageClickOptions{Timeout: &timeoutOpt})

	case "type":
		return e.page.Fill(action.Selector, action.Value)

	case "wait":
		if action.Selector != "" {
			_, err := e.page.WaitForSelector(action.Selector, playwright.PageWaitForSelectorOptions{Timeout: &timeoutOpt})
			return err
		}
		state := playwright.LoadState("networkidle")
		return e.page.WaitForLoadState(playwright.PageWaitForLoadStateOptions{State: &state})

	case "screenshot":
		_, err := e.takeScreenshot(ctx, action.Value)
		return err

	case "evaluate":
		_, err := e.page.Evaluate(action.Script)
		return err

	case "hover":
		return e.page.Hover(action.Selector)

	case "select":
		_, err := e.page.SelectOption(action.Selector, playwright.SelectOptionValues{Values: &[]string{action.Value}})
		return err

	case "check":
		return e.page.Check(action.Selector)

	case "uncheck":
		return e.page.Uncheck(action.Selector)

	case "press":
		return e.page.Press(action.Selector, action.Value)

	case "goBack":
		_, err := e.page.GoBack()
		return err

	case "goForward":
		_, err := e.page.GoForward()
		return err

	case "reload":
		_, err := e.page.Reload()
		return err

	default:
		return fmt.Errorf("unknown action type: %s", action.Type)
	}
}

func (e *WebExecutor) takeScreenshot(ctx context.Context, name string) (string, error) {
	if e.page == nil || e.config.ScreenshotDir == "" {
		return "", nil
	}

	filename := fmt.Sprintf("%s_%d.png", name, time.Now().UnixMilli())
	filepath := filepath.Join(e.config.ScreenshotDir, filename)

	_, err := e.page.Screenshot(playwright.PageScreenshotOptions{
		Path:     playwright.String(filepath),
		FullPage: playwright.Bool(true),
	})
	if err != nil {
		return "", fmt.Errorf("failed to take screenshot: %w", err)
	}

	return filepath, nil
}

func (e *WebExecutor) Stop(ctx context.Context) error {
	if e.page != nil {
		e.page.Close()
	}
	if e.context != nil {
		e.context.Close()
	}
	if e.browser != nil {
		e.browser.Close()
	}
	if e.playwright != nil {
		e.playwright.Stop()
	}
	return nil
}
