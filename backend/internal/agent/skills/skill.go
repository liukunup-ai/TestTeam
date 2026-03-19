// Package skills provides skill loading, registration and execution for the agent runtime.
package skills

import (
	"context"
)

// SkillHandler is the function type that handles skill execution.
type SkillHandler func(ctx context.Context, input string) (string, error)

// Skill represents a callable skill with metadata and handler.
type Skill struct {
	Name        string       // Unique name of the skill
	Description string       // Human-readable description
	Prompt      string       // System prompt for LLM context
	Handler     SkillHandler // Function to execute the skill
}

// NewSkill creates a new Skill with the given parameters.
func NewSkill(name, description, prompt string, handler SkillHandler) *Skill {
	return &Skill{
		Name:        name,
		Description: description,
		Prompt:      prompt,
		Handler:     handler,
	}
}
