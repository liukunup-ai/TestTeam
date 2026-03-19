// Package ios provides iOS automation via Appium/WDA.
package ios

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// Tool executes Appium commands for iOS devices.
type Tool struct{}

// NewTool creates a new iOS tool.
func NewTool() *Tool {
	return &Tool{}
}

// Name returns the tool name.
func (t *Tool) Name() string {
	return "ios_appium"
}

// Description returns the tool description.
func (t *Tool) Description() string {
	return "Execute Appium commands for iOS automation (e.g., tap, swipe, screenshot, element interactions)"
}

// Execute executes an Appium command.
func (t *Tool) Execute(ctx context.Context, args map[string]interface{}) (map[string]interface{}, error) {
	action, ok := args["action"].(string)
	if !ok || action == "" {
		return nil, fmt.Errorf("action is required (e.g., tap, swipe, screenshot)")
	}

	// Appium WDA endpoint (configure via environment or config)
	wdaURL := "http://localhost:4723" // Default WDA URL

	var reqBody map[string]interface{}
	switch action {
	case "tap":
		reqBody = map[string]interface{}{
			"action":  "tap",
			"element": args["element"],
		}
	case "swipe":
		reqBody = map[string]interface{}{
			"action":   "swipe",
			"startX":   args["startX"],
			"startY":   args["startY"],
			"endX":     args["endX"],
			"endY":     args["endY"],
			"duration": args["duration"],
		}
	case "screenshot":
		reqBody = map[string]interface{}{
			"action": "screenshot",
		}
	default:
		return nil, fmt.Errorf("unsupported action: %s", action)
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", wdaURL, bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute Appium command: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Appium command failed with status: %d", resp.StatusCode)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}
