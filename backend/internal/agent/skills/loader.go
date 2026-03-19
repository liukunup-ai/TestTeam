// Package skills provides skill loading, registration and execution for the agent runtime.
package skills

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	// SkillFileName is the expected filename for skill definition files.
	SkillFileName = "SKILL.md"
	// NamePrefix is the prefix for skill name in SKILL.md
	NamePrefix = "# Name:"
	// DescriptionPrefix is the prefix for skill description in SKILL.md
	DescriptionPrefix = "## Description"
	// PromptPrefix is the prefix for skill prompt in SKILL.md
	PromptPrefix = "## Prompt"
)

// Loader handles loading skills from the filesystem.
type Loader struct {
	registry *SkillRegistry
}

// NewLoader creates a new Loader with the given registry.
func NewLoader(registry *SkillRegistry) *Loader {
	return &Loader{
		registry: registry,
	}
}

// LoadFromDir loads all skills from the given directory.
// It looks for SKILL.md files in subdirectories.
func (l *Loader) LoadFromDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("failed to read skills directory: %w", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		skillPath := filepath.Join(dir, entry.Name(), SkillFileName)
		if _, err := os.Stat(skillPath); os.IsNotExist(err) {
			continue
		}

		if err := l.LoadFromFile(skillPath, entry.Name()); err != nil {
			return fmt.Errorf("failed to load skill from %s: %w", skillPath, err)
		}
	}

	return nil
}

// LoadFromFile loads a skill from a SKILL.md file.
// The skillName parameter is used as the skill name if not specified in the file.
func (l *Loader) LoadFromFile(path, skillName string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("failed to open skill file: %w", err)
	}
	defer file.Close()

	name, description, prompt, err := parseSkillFile(file)
	if err != nil {
		return fmt.Errorf("failed to parse skill file: %w", err)
	}

	// Use directory name if name is not specified in file
	if name == "" {
		name = skillName
	}

	if name == "" {
		return errors.New("skill name is required")
	}

	skill := NewSkill(name, description, prompt, nil)
	return l.registry.Register(skill)
}

// parseSkillFile parses a SKILL.md file and extracts name, description, and prompt.
func parseSkillFile(file *os.File) (name, description, prompt string, err error) {
	scanner := bufio.NewScanner(file)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return "", "", "", err
	}

	// Parse name from first line
	for _, line := range lines {
		if strings.HasPrefix(line, NamePrefix) {
			name = strings.TrimSpace(strings.TrimPrefix(line, NamePrefix))
			break
		}
	}

	// Find sections
	descriptionStart := -1
	promptStart := -1

	for i, line := range lines {
		if strings.HasPrefix(line, DescriptionPrefix) {
			descriptionStart = i + 1
		}
		if strings.HasPrefix(line, PromptPrefix) {
			promptStart = i + 1
			break
		}
	}

	// Extract description
	if descriptionStart > 0 {
		end := len(lines)
		if promptStart > 0 {
			end = promptStart - 1
		}
		var descLines []string
		for i := descriptionStart; i < end; i++ {
			line := strings.TrimSpace(lines[i])
			if line != "" && !strings.HasPrefix(line, "#") {
				descLines = append(descLines, line)
			}
		}
		description = strings.TrimSpace(strings.Join(descLines, " "))
	}

	// Extract prompt
	if promptStart > 0 {
		var promptLines []string
		for i := promptStart; i < len(lines); i++ {
			line := lines[i]
			if strings.HasPrefix(line, "##") {
				break
			}
			promptLines = append(promptLines, line)
		}
		// Remove leading/trailing empty lines
		prompt = strings.TrimSpace(strings.Join(promptLines, "\n"))
	}

	return name, description, prompt, nil
}
