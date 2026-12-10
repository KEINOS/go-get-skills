package getskills

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"go.yaml.in/yaml/v3"
)

// ErrInvalidSkill indicates missing or invalid YAML front matter.
var ErrInvalidSkill = errors.New("invalid skill front matter")

func parseSkillMd(content string) (Skill, error) {
	header, body, err := splitFrontMatter(content)
	if err != nil {
		return Skill{}, err
	}

	decoder := yaml.NewDecoder(strings.NewReader(header))

	var fields map[string]any

	err = decoder.Decode(&fields)
	if err != nil {
		return Skill{}, fmt.Errorf("decode YAML: %w: %w", ErrInvalidSkill, err)
	}

	var extra any

	err = decoder.Decode(&extra)
	if !errors.Is(err, io.EOF) {
		return Skill{}, fmt.Errorf("expected one YAML document: %w", ErrInvalidSkill)
	}

	name, nameOK := fields["name"].(string)

	description, descriptionOK := fields["description"].(string)
	if !nameOK || !descriptionOK || strings.TrimSpace(name) == "" || strings.TrimSpace(description) == "" {
		return Skill{}, fmt.Errorf("name and description must be nonempty strings: %w", ErrInvalidSkill)
	}

	return Skill{Name: name, Description: description, Path: "", Body: body}, nil
}

func splitFrontMatter(content string) (string, string, error) {
	content = strings.TrimPrefix(content, "\ufeff")

	first, remaining, found := strings.Cut(content, "\n")
	if !found || strings.TrimSuffix(first, "\r") != "---" {
		return "", "", fmt.Errorf("missing opening ---: %w", ErrInvalidSkill)
	}

	offset := 0
	for offset < len(remaining) {
		line, rest, hasNewline := strings.Cut(remaining[offset:], "\n")
		if strings.TrimSuffix(line, "\r") == "---" {
			return remaining[:offset], rest, nil
		}

		if !hasNewline {
			break
		}

		offset += len(line) + 1
	}

	return "", "", fmt.Errorf("missing closing ---: %w", ErrInvalidSkill)
}
