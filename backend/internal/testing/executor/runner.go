// Package executor provides test runner capabilities.
package executor

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// TestRunner manages the execution of test cases.
type TestRunner struct {
	executor *WebExecutor
	config   *RunnerConfig
	results  []TestResult
	mu       sync.Mutex
}

// RunnerConfig holds configuration for the test runner.
type RunnerConfig struct {
	Parallel       bool   `json:"parallel"`
	MaxWorkers     int    `json:"max_workers"`
	RetryCount     int    `json:"retry_count"`
	RetryDelay     int    `json:"retry_delay"` // milliseconds
	ContinueOnFail bool   `json:"continue_on_fail"`
	ReportFormat   string `json:"report_format"` // json, html, junit
	OutputDir      string `json:"output_dir"`
}

// DefaultRunnerConfig returns default runner configuration.
func DefaultRunnerConfig() *RunnerConfig {
	return &RunnerConfig{
		Parallel:       false,
		MaxWorkers:     3,
		RetryCount:     0,
		RetryDelay:     1000,
		ContinueOnFail: true,
		ReportFormat:   "json",
		OutputDir:      "./test-results",
	}
}

// TestSuite represents a collection of test cases.
type TestSuite struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	TestCases   []*TestCase `json:"tests"`
	Timestamp   time.Time   `json:"timestamp"`
}

// TestSuiteResult represents the result of a test suite execution.
type TestSuiteResult struct {
	Name          string        `json:"name"`
	StartTime     time.Time     `json:"start_time"`
	EndTime       time.Time     `json:"end_time"`
	TotalTests    int           `json:"total"`
	Passed        int           `json:"passed"`
	Failed        int           `json:"failed"`
	Skipped       int           `json:"skipped"`
	Results       []*TestResult `json:"results"`
	TotalDuration int64         `json:"duration"` // milliseconds
}

// NewTestRunner creates a new test runner.
func NewTestRunner(executor *WebExecutor, config *RunnerConfig) *TestRunner {
	if config == nil {
		config = DefaultRunnerConfig()
	}

	return &TestRunner{
		executor: executor,
		config:   config,
		results:  make([]TestResult, 0),
	}
}

// RunTestSuite executes a test suite and returns the results.
func (r *TestRunner) RunTestSuite(ctx context.Context, suite *TestSuite) (*TestSuiteResult, error) {
	result := &TestSuiteResult{
		Name:      suite.Name,
		StartTime: time.Now(),
		Results:   make([]*TestResult, 0),
	}

	// Initialize results slice
	r.mu.Lock()
	r.results = make([]TestResult, 0, len(suite.TestCases))
	r.mu.Unlock()

	if r.config.Parallel {
		err := r.runParallel(ctx, suite.TestCases)
		if err != nil {
			return result, fmt.Errorf("parallel execution failed: %w", err)
		}
	} else {
		err := r.runSequential(ctx, suite.TestCases)
		if err != nil {
			return result, fmt.Errorf("sequential execution failed: %w", err)
		}
	}

	// Collect results
	r.mu.Lock()
	for i := range r.results {
		result.Results = append(result.Results, &r.results[i])
	}
	r.mu.Unlock()

	// Calculate statistics
	result.EndTime = time.Now()
	result.TotalDuration = result.EndTime.Sub(result.StartTime).Milliseconds()
	result.TotalTests = len(suite.TestCases)

	for _, res := range result.Results {
		switch res.Status {
		case "passed":
			result.Passed++
		case "failed":
			result.Failed++
		case "skipped":
			result.Skipped++
		}
	}

	return result, nil
}

// runSequential executes test cases one by one.
func (r *TestRunner) runSequential(ctx context.Context, tests []*TestCase) error {
	for _, testCase := range tests {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		res, err := r.executeWithRetry(ctx, testCase)
		if err != nil {
			if !r.config.ContinueOnFail {
				return fmt.Errorf("test %s failed: %w", testCase.Name, err)
			}
		}

		r.mu.Lock()
		r.results = append(r.results, *res)
		r.mu.Unlock()
	}

	return nil
}

// runParallel executes test cases concurrently.
func (r *TestRunner) runParallel(ctx context.Context, tests []*TestCase) error {
	maxWorkers := r.config.MaxWorkers
	if maxWorkers <= 0 {
		maxWorkers = 3
	}

	sem := make(chan struct{}, maxWorkers)
	var wg sync.WaitGroup
	var errs []error
	var errMu sync.Mutex

	for _, testCase := range tests {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case sem <- struct{}{}:
		}

		wg.Add(1)
		go func(tc *TestCase) {
			defer wg.Done()
			defer func() { <-sem }()

			res, err := r.executeWithRetry(ctx, tc)
			if err != nil {
				errMu.Lock()
				errs = append(errs, err)
				errMu.Unlock()
			}

			r.mu.Lock()
			r.results = append(r.results, *res)
			r.mu.Unlock()
		}(testCase)
	}

	wg.Wait()

	if len(errs) > 0 && !r.config.ContinueOnFail {
		return fmt.Errorf("%d tests failed", len(errs))
	}

	return nil
}

// executeWithRetry executes a test case with retry logic.
func (r *TestRunner) executeWithRetry(ctx context.Context, testCase *TestCase) (*TestResult, error) {
	var lastErr error
	retryCount := r.config.RetryCount

	for i := 0; i <= retryCount; i++ {
		if i > 0 {
			// Wait before retry
			delay := time.Duration(r.config.RetryDelay) * time.Millisecond
			time.Sleep(delay)
		}

		result, err := r.executor.ExecuteTest(ctx, testCase)
		if err != nil {
			lastErr = err
			continue
		}

		if result.Status == "passed" {
			return result, nil
		}

		if result.Status == "failed" {
		lastErr = fmt.Errorf("%s", result.Error)
			continue
		}

		// Status is skipped
		return result, nil
	}

	return &TestResult{
		ID:       testCase.ID,
		Name:     testCase.Name,
		Status:   "failed",
		Error:    fmt.Sprintf("failed after %d retries: %v", retryCount, lastErr),
		Metadata: testCase.Metadata,
	}, lastErr
}

// GetResults returns all collected test results.
func (r *TestRunner) GetResults() []TestResult {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.results
}

// GenerateReport generates a report in the specified format.
func (r *TestRunner) GenerateReport(suiteResult *TestSuiteResult, format string) ([]byte, error) {
	switch format {
	case "json":
		return json.MarshalIndent(suiteResult, "", "  ")
	case "html":
		return r.generateHTMLReport(suiteResult)
	case "junit":
		return r.generateJUnitReport(suiteResult)
	default:
		return json.MarshalIndent(suiteResult, "", "  ")
	}
}

// generateHTMLReport generates an HTML report.
func (r *TestRunner) generateHTMLReport(result *TestSuiteResult) ([]byte, error) {
	html := fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
    <title>Test Results - %s</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; }
        .summary { background: #f5f5f5; padding: 15px; border-radius: 5px; }
        .passed { color: green; }
        .failed { color: red; }
        .skipped { color: orange; }
        table { border-collapse: collapse; width: 100%%; margin-top: 20px; }
        th, td { border: 1px solid #ddd; padding: 8px; text-align: left; }
        th { background-color: #4CAF50; color: white; }
    </style>
</head>
<body>
    <h1>Test Results: %s</h1>
    <div class="summary">
        <p><strong>Total:</strong> %d</p>
        <p class="passed"><strong>Passed:</strong> %d</p>
        <p class="failed"><strong>Failed:</strong> %d</p>
        <p class="skipped"><strong>Skipped:</strong> %d</p>
        <p><strong>Duration:</strong> %dms</p>
    </div>
    <table>
        <tr>
            <th>Test Name</th>
            <th>Status</th>
            <th>Duration (ms)</th>
            <th>Error</th>
        </tr>
`, result.Name, result.Name, result.TotalTests, result.Passed, result.Failed, result.Skipped, result.TotalDuration)

	for _, res := range result.Results {
		statusClass := res.Status
		errorCell := ""
		if res.Error != "" {
			errorCell = fmt.Sprintf("<td>%s</td>", res.Error)
		} else {
			errorCell = "<td>-</td>"
		}
		html += fmt.Sprintf("        <tr>\n            <td>%s</td>\n            <td class=\"%s\">%s</td>\n            <td>%d</td>\n%s        </tr>\n", res.Name, statusClass, res.Status, res.Duration, errorCell)
	}

	html += `    </table>
</body>
</html>`

	return []byte(html), nil
}

// generateJUnitReport generates a JUnit XML report.
func (r *TestRunner) generateJUnitReport(result *TestSuiteResult) ([]byte, error) {
	xml := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<testsuite name="%s" tests="%d" failures="%d" skipped="%d" time="%.3f">
`, result.Name, result.TotalTests, result.Failed, result.Skipped, float64(result.TotalDuration)/1000)

	for _, res := range result.Results {
		xml += fmt.Sprintf(`  <testcase name="%s" time="%.3f">
`, res.Name, float64(res.Duration)/1000)
		if res.Status == "failed" {
			xml += fmt.Sprintf(`    <failure message="%s">%s</failure>
`, res.Error, res.Error)
		} else if res.Status == "skipped" {
			xml += `    <skipped/>
`
		}
		xml += `  </testcase>
`
	}

	xml += `</testsuite>`

	return []byte(xml), nil
}
