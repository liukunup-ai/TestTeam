// Package skills provides skill loading, registration and execution for the agent runtime.
package skills

import (
	"context"
	"errors"
	"sync"
)

var (
	// ErrSkillNotFound is returned when a skill is not found in the registry.
	ErrSkillNotFound = errors.New("skill not found")
	// ErrSkillAlreadyExists is returned when trying to register a skill that already exists.
	ErrSkillAlreadyExists = errors.New("skill already exists")
)

// SkillRegistry manages skill registration and lookup.
type SkillRegistry struct {
	skills map[string]*Skill
	mu     sync.RWMutex
}

// NewSkillRegistry creates a new empty SkillRegistry.
func NewSkillRegistry() *SkillRegistry {
	return &SkillRegistry{
		skills: make(map[string]*Skill),
	}
}

// Register adds a skill to the registry.
func (r *SkillRegistry) Register(skill *Skill) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if skill == nil {
		return errors.New("skill cannot be nil")
	}
	if skill.Name == "" {
		return errors.New("skill name cannot be empty")
	}

	if _, exists := r.skills[skill.Name]; exists {
		return ErrSkillAlreadyExists
	}

	r.skills[skill.Name] = skill
	return nil
}

// Get retrieves a skill by name.
func (r *SkillRegistry) Get(name string) (*Skill, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	skill, exists := r.skills[name]
	if !exists {
		return nil, ErrSkillNotFound
	}
	return skill, nil
}

// Has checks if a skill exists in the registry.
func (r *SkillRegistry) Has(name string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, exists := r.skills[name]
	return exists
}

// List returns all registered skills.
func (r *SkillRegistry) List() []*Skill {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*Skill, 0, len(r.skills))
	for _, skill := range r.skills {
		result = append(result, skill)
	}
	return result
}

// Unregister removes a skill from the registry.
func (r *SkillRegistry) Unregister(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.skills[name]; !exists {
		return ErrSkillNotFound
	}

	delete(r.skills, name)
	return nil
}

// Execute runs a skill by name with the given input.
func (r *SkillRegistry) Execute(ctx context.Context, name, input string) (string, error) {
	skill, err := r.Get(name)
	if err != nil {
		return "", err
	}

	if skill.Handler == nil {
		return "", errors.New("skill handler is nil")
	}

	return skill.Handler(ctx, input)
}
