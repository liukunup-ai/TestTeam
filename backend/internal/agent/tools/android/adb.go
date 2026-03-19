// Package android provides Android automation via ADB.
package android

import (
	"context"
	"fmt"
	"os/exec"
)

// Tool executes ADB commands on Android devices.
type Tool struct{}

// NewTool creates a new Android tool.
func NewTool() *Tool {
	return &Tool{}
}

// Name returns the tool name.
func (t *Tool) Name() string {
	return "android_adb"
}

// Description returns the tool description.
func (t *Tool) Description() string {
	return "Execute ADB commands for Android automation (e.g., install, tap, swipe, screenshot)"
}

// Execute executes an ADB command.
func (t *Tool) Execute(ctx context.Context, args map[string]interface{}) (map[string]interface{}, error) {
	cmd, ok := args["command"].(string)
	if !ok || cmd == "" {
		return nil, fmt.Errorf("command is required")
	}

	// Execute ADB command
	output, err := exec.Command("adb", cmd).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("adb command failed: %w", err)
	}

	return map[string]interface{}{
		"output":  string(output),
		"command": cmd,
	}, nil
}
