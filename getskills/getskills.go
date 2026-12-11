// Package getskills retrieves skill information from SKILL.md files.
package getskills

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// ErrInvalidOptions indicates an invalid exploration rule.
var ErrInvalidOptions = errors.New("invalid exploration options")

// Skill contains skill metadata, its root-relative file path, and its Markdown body.
type Skill struct {
	Name        string `json:"name"        xml:"name"`
	Description string `json:"description" xml:"description"`
	Path        string `json:"path"        xml:"path"`
	Body        string `json:"-"           xml:"-"`
}

// Options controls root-relative exclusions and explicit access to hidden directories.
// Ignore takes precedence over Allow. Rules are literal, case-sensitive paths,
// not glob patterns. Allow also permits hidden ancestors of each allowed path,
// including their own skills and visible descendants, but not other hidden children.
type Options struct {
	Ignore []string
	Allow  []string
}

// GetSkills recursively reads skills with default exploration rules.
func GetSkills(root string) ([]Skill, error) {
	return Scan(root, Options{Ignore: nil, Allow: nil})
}

// Scan reads skills in path order. Hidden entries are excluded unless a hidden
// directory is explicitly allowed. Descendant symlinks are always skipped.
// No partial result is returned when discovery, reading, or parsing fails.
func Scan(root string, options Options) ([]Skill, error) {
	rules, err := normalizeOptions(options)
	if err != nil {
		return nil, err
	}

	directory, err := os.OpenRoot(root)
	if err != nil {
		return nil, fmt.Errorf("open root %q: %w", root, err)
	}
	defer func() { _ = directory.Close() }()

	collector := scanner{directory: directory.FS(), rules: rules, skills: make([]Skill, 0)}

	err = fs.WalkDir(collector.directory, ".", collector.visit)
	if err != nil {
		return nil, fmt.Errorf("scan %q: %w", root, err)
	}

	slices.SortFunc(collector.skills, func(left, right Skill) int { return cmp.Compare(left.Path, right.Path) })

	return collector.skills, nil
}

type scanner struct {
	directory fs.FS
	rules     Options
	skills    []Skill
}

func (scan *scanner) visit(path string, entry fs.DirEntry, walkErr error) error {
	if walkErr != nil {
		return fmt.Errorf("access %q: %w", path, walkErr)
	}

	if path != "." && scan.rules.excluded(path, entry.Name()) {
		if entry.IsDir() {
			return fs.SkipDir
		}

		return nil
	}

	if entry.IsDir() || !entry.Type().IsRegular() || entry.Name() != "SKILL.md" {
		return nil
	}

	content, err := fs.ReadFile(scan.directory, path)
	if err != nil {
		return fmt.Errorf("read %q: %w", path, err)
	}

	skill, err := parseSkillMd(string(content))
	if err != nil {
		return fmt.Errorf("parse %q: %w", path, err)
	}

	skill.Path = path
	scan.skills = append(scan.skills, skill)

	return nil
}

func normalizeOptions(options Options) (Options, error) {
	result := Options{Ignore: make([]string, 0, len(options.Ignore)), Allow: make([]string, 0, len(options.Allow))}
	for _, group := range []struct {
		input  []string
		output *[]string
	}{
		{options.Ignore, &result.Ignore}, {options.Allow, &result.Allow},
	} {
		for _, path := range group.input {
			if path == "" || filepath.IsAbs(path) {
				return Options{}, fmt.Errorf("path %q must be root-relative: %w", path, ErrInvalidOptions)
			}

			clean := filepath.ToSlash(filepath.Clean(path))
			if !fs.ValidPath(clean) {
				return Options{}, fmt.Errorf("path %q leaves the root: %w", path, ErrInvalidOptions)
			}

			*group.output = append(*group.output, clean)
		}
	}

	return result, nil
}

func (options Options) excluded(path, name string) bool {
	for _, ignored := range options.Ignore {
		if ignored == "." || path == ignored || strings.HasPrefix(path, ignored+"/") {
			return true
		}
	}

	if !strings.HasPrefix(name, ".") {
		return false
	}

	for _, allowed := range options.Allow {
		if path == allowed || strings.HasPrefix(allowed, path+"/") {
			return false
		}
	}

	return true
}
